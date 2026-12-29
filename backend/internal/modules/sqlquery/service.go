package sqlquery

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/datasource"
)

const (
	defaultMaxRows      = 1000
	maxRowsCeiling      = 10000
	defaultQueryTimeout = 30 * time.Second
	maxQueryTimeout     = 120 * time.Second
)

type Service struct {
	datasources *datasource.Service
}

func NewService(datasources *datasource.Service) *Service {
	return &Service{datasources: datasources}
}

// Execute roda um comando na fonte de dados escolhida. Comandos que devolvem linhas
// voltam com colunas e linhas; os demais, com a contagem de linhas afetadas.
func (s *Service) Execute(ctx context.Context, req dto.SQLQueryRequest) (*dto.SQLQueryResult, error) {
	command := strings.TrimSpace(req.SQL)
	if command == "" {
		return nil, ErrSQLObrigatorio
	}
	if req.DatasourceID <= 0 {
		return nil, ErrFonteNaoInformada
	}

	conn, err := s.connect(ctx, req.DatasourceID)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(ctx, resolveTimeout(conn.TimeoutSeconds))
	defer cancel()

	started := time.Now()

	if isResultSetStatement(command) {
		result, err := runQuery(ctx, conn, command, resolveMaxRows(req.MaxRows))
		if err != nil {
			return nil, executionError(conn, err)
		}
		result.ElapsedMS = time.Since(started).Milliseconds()
		return result, nil
	}

	outcome, err := conn.DB.ExecContext(ctx, command)
	if err != nil {
		return nil, executionError(conn, err)
	}

	result := &dto.SQLQueryResult{
		Columns:     []string{},
		Rows:        [][]any{},
		ElapsedMS:   time.Since(started).Milliseconds(),
		IsResultSet: false,
	}
	// Nem todo driver informa linhas afetadas; nesse caso o campo fica ausente.
	if affected, err := outcome.RowsAffected(); err == nil {
		result.RowsAffected = &affected
	}
	return result, nil
}

// ListSchemaObjects lista tabelas e views da fonte de dados, para o navegador de objetos.
func (s *Service) ListSchemaObjects(ctx context.Context, datasourceID int) ([]dto.SQLSchemaObject, error) {
	if datasourceID <= 0 {
		return nil, ErrFonteNaoInformada
	}

	conn, err := s.connect(ctx, datasourceID)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	query, err := schemaObjectsQuery(conn.Type)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, resolveTimeout(conn.TimeoutSeconds))
	defer cancel()

	rows, err := conn.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, executionError(conn, err)
	}
	defer rows.Close()

	objects := make([]dto.SQLSchemaObject, 0, 64)
	for rows.Next() {
		var (
			name       string
			objectType string
			schema     sql.NullString
		)
		if err := rows.Scan(&name, &objectType, &schema); err != nil {
			return nil, executionError(conn, err)
		}

		object := dto.SQLSchemaObject{
			Name:   strings.TrimSpace(name),
			Type:   strings.ToLower(strings.TrimSpace(objectType)),
			Schema: strings.TrimSpace(schema.String),
		}
		if keepSchemaObject(object) {
			objects = append(objects, object)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, executionError(conn, err)
	}
	return objects, nil
}

func (s *Service) connect(ctx context.Context, datasourceID int) (*datasource.Connection, error) {
	conn, err := s.datasources.Connect(ctx, datasourceID)
	if err != nil {
		if errors.Is(err, datasource.ErrFonteInexistente) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %w", ErrConexao, err)
	}
	return conn, nil
}

func runQuery(
	ctx context.Context,
	conn *datasource.Connection,
	command string,
	maxRows int,
) (*dto.SQLQueryResult, error) {
	rows, err := conn.DB.QueryContext(ctx, command)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	result := &dto.SQLQueryResult{
		Columns:     columns,
		Rows:        make([][]any, 0, 64),
		IsResultSet: true,
	}

	for rows.Next() {
		// Ao chegar no limite ainda há Next() verdadeiro, o que revela o truncamento sem
		// precisar trazer o resto do resultado.
		if len(result.Rows) >= maxRows {
			result.Truncated = true
			break
		}

		values := make([]any, len(columns))
		targets := make([]any, len(columns))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, err
		}
		for i := range values {
			values[i] = normalizeValue(values[i])
		}
		result.Rows = append(result.Rows, values)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	result.RowCount = len(result.Rows)
	return result, nil
}

// normalizeValue deixa o valor pronto para JSON, já que o driver devolve tipos crus.
func normalizeValue(value any) any {
	switch typed := value.(type) {
	case nil:
		return nil
	case []byte:
		if utf8.Valid(typed) {
			return string(typed)
		}
		// Coluna binária não tem representação em texto; hexadecimal é legível no grid.
		return fmt.Sprintf("0x%X", typed)
	case time.Time:
		return typed.Format(time.RFC3339)
	default:
		return value
	}
}

func resolveMaxRows(requested int) int {
	if requested <= 0 {
		return defaultMaxRows
	}
	if requested > maxRowsCeiling {
		return maxRowsCeiling
	}
	return requested
}

func resolveTimeout(seconds int) time.Duration {
	if seconds <= 0 {
		return defaultQueryTimeout
	}

	timeout := time.Duration(seconds) * time.Second
	if timeout > maxQueryTimeout {
		return maxQueryTimeout
	}
	return timeout
}

// isResultSetStatement decide entre Query e Exec pelo início do comando, ignorando
// comentários. É a mesma heurística de qualquer console SQL: não valida o comando.
func isResultSetStatement(command string) bool {
	normalized := strings.ToUpper(stripLeadingComments(command))
	for _, prefix := range []string{"SELECT", "WITH", "PRAGMA", "EXPLAIN", "SHOW", "VALUES", "DESCRIBE", "DESC "} {
		if strings.HasPrefix(normalized, prefix) {
			return true
		}
	}
	return false
}

func stripLeadingComments(command string) string {
	rest := strings.TrimSpace(command)
	for {
		switch {
		case strings.HasPrefix(rest, "--"):
			if end := strings.IndexAny(rest, "\r\n"); end >= 0 {
				rest = strings.TrimSpace(rest[end+1:])
				continue
			}
			return ""
		case strings.HasPrefix(rest, "/*"):
			if end := strings.Index(rest, "*/"); end >= 0 {
				rest = strings.TrimSpace(rest[end+2:])
				continue
			}
			return ""
		default:
			return rest
		}
	}
}

// executionError traz a mensagem do banco para o usuário, sem os valores protegidos.
func executionError(conn *datasource.Connection, err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: tempo limite excedido ao executar o comando", ErrConsultaInvalida)
	}
	return fmt.Errorf("%w: %s", ErrConsultaInvalida, conn.Redact(err.Error()))
}
