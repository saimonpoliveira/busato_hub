package sqlquery

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/datasource"
	"github.com/busato/hub/backend/internal/secrets"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

const controlSchema = `
CREATE TABLE z_datasource (
	id   INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	type TEXT NOT NULL
);

CREATE TABLE z_datasource_property (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	datasource_id INTEGER NOT NULL,
	property      TEXT NOT NULL,
	value         TEXT,
	encrypted     INTEGER NOT NULL DEFAULT 0,
	from_template INTEGER NOT NULL DEFAULT 0,
	FOREIGN KEY (datasource_id) REFERENCES z_datasource(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX z_datasource_property_key ON z_datasource_property(datasource_id, property);

CREATE TABLE z_properties_datasource (
	id        INTEGER PRIMARY KEY AUTOINCREMENT,
	type      TEXT NOT NULL,
	property  TEXT NOT NULL,
	value     TEXT,
	encrypted INTEGER NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX z_properties_datasource_key ON z_properties_datasource(type, property);
`

// newTestService monta o serviço sobre a base de controle em memória e uma fonte de dados
// SQLite real em arquivo, para exercitar a execução de ponta a ponta.
func newTestService(t *testing.T, targetPath string) (*Service, int) {
	t.Helper()

	controlDB, err := sqlx.Connect("sqlite", "file::memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("conectar base de controle: %v", err)
	}
	controlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = controlDB.Close() })

	if _, err := controlDB.Exec(controlSchema); err != nil {
		t.Fatalf("criar schema de controle: %v", err)
	}

	key := make([]byte, secrets.KeySize)
	for i := range key {
		key[i] = byte(i)
	}
	cipher, err := secrets.NewCipher(key)
	if err != nil {
		t.Fatalf("criar cifra de teste: %v", err)
	}

	datasources := datasource.NewService(datasource.NewRepository(controlDB, cipher))
	ctx := context.Background()

	created, err := datasources.Create(ctx, dto.DatasourceCreateRequest{
		Name: "Base de teste",
		Type: datasource.TypeSQLite,
	})
	if err != nil {
		t.Fatalf("criar fonte de dados: %v", err)
	}

	path := targetPath
	if _, err := datasources.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
		DatasourceID: created.ID,
		Property:     "path",
		Value:        &path,
	}); err != nil {
		t.Fatalf("gravar propriedade path: %v", err)
	}

	return NewService(datasources), created.ID
}

// newTargetDatabase cria o banco SQLite consultado pelos testes.
func newTargetDatabase(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "alvo.db")
	db, err := sqlx.Connect("sqlite", path)
	if err != nil {
		t.Fatalf("criar banco alvo: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`
		CREATE TABLE cliente (id INTEGER PRIMARY KEY, nome TEXT, criado_em TEXT);
		CREATE VIEW cliente_ativo AS SELECT * FROM cliente;
		INSERT INTO cliente (id, nome, criado_em) VALUES
			(1, 'Alfa', '2026-01-01'),
			(2, 'Beta', '2026-01-02'),
			(3, NULL, NULL);
	`); err != nil {
		t.Fatalf("popular banco alvo: %v", err)
	}
	return path
}

func execute(t *testing.T, svc *Service, datasourceID int, command string, maxRows int) *dto.SQLQueryResult {
	t.Helper()

	result, err := svc.Execute(context.Background(), dto.SQLQueryRequest{
		DatasourceID: datasourceID,
		SQL:          command,
		MaxRows:      maxRows,
	})
	if err != nil {
		t.Fatalf("executar %q: %v", command, err)
	}
	return result
}

func TestExecuteSelectDevolveColunasELinhas(t *testing.T) {
	svc, id := newTestService(t, newTargetDatabase(t))

	result := execute(t, svc, id, "SELECT id, nome FROM cliente ORDER BY id", 0)

	if !result.IsResultSet {
		t.Fatal("esperado resultado com linhas")
	}
	if len(result.Columns) != 2 || result.Columns[0] != "id" || result.Columns[1] != "nome" {
		t.Fatalf("colunas inesperadas: %v", result.Columns)
	}
	if result.RowCount != 3 || len(result.Rows) != 3 {
		t.Fatalf("esperado 3 linhas, obtido %d", result.RowCount)
	}
	if result.Rows[0][1] != "Alfa" {
		t.Fatalf("valor inesperado na primeira linha: %v", result.Rows[0])
	}
	if result.Rows[2][1] != nil {
		t.Fatalf("nulo deveria continuar nulo, obtido %v", result.Rows[2][1])
	}
	if result.Truncated {
		t.Fatal("resultado completo não deveria vir marcado como truncado")
	}
}

func TestExecuteRepeteNomeDeColuna(t *testing.T) {
	svc, id := newTestService(t, newTargetDatabase(t))

	result := execute(t, svc, id, "SELECT c.id, o.id FROM cliente c JOIN cliente o ON o.id = c.id", 0)

	if len(result.Columns) != 2 {
		t.Fatalf("as duas colunas homônimas deveriam aparecer: %v", result.Columns)
	}
	for _, row := range result.Rows {
		if len(row) != 2 {
			t.Fatalf("cada linha deveria ter 2 valores, obtido %v", row)
		}
	}
}

func TestExecuteMarcaTruncamento(t *testing.T) {
	svc, id := newTestService(t, newTargetDatabase(t))

	result := execute(t, svc, id, "SELECT id FROM cliente ORDER BY id", 2)

	if !result.Truncated {
		t.Fatal("esperado truncamento com max_rows menor que o total")
	}
	if result.RowCount != 2 {
		t.Fatalf("esperado 2 linhas, obtido %d", result.RowCount)
	}
}

func TestExecuteComandoSemResultado(t *testing.T) {
	svc, id := newTestService(t, newTargetDatabase(t))

	result := execute(t, svc, id, "UPDATE cliente SET nome = 'Gama' WHERE id = 1", 0)

	if result.IsResultSet {
		t.Fatal("UPDATE não devolve linhas")
	}
	if result.RowsAffected == nil || *result.RowsAffected != 1 {
		t.Fatalf("esperado 1 linha afetada, obtido %v", result.RowsAffected)
	}
}

func TestExecuteErroDoBancoVoltaComoConsultaInvalida(t *testing.T) {
	svc, id := newTestService(t, newTargetDatabase(t))

	_, err := svc.Execute(context.Background(), dto.SQLQueryRequest{
		DatasourceID: id,
		SQL:          "SELECT * FROM nao_existe",
	})

	if !errors.Is(err, ErrConsultaInvalida) {
		t.Fatalf("esperado ErrConsultaInvalida, obtido %v", err)
	}
	if !strings.Contains(err.Error(), "nao_existe") {
		t.Fatalf("mensagem deveria citar o objeto ausente: %v", err)
	}
}

func TestExecuteValidaEntrada(t *testing.T) {
	svc, id := newTestService(t, newTargetDatabase(t))
	ctx := context.Background()

	if _, err := svc.Execute(ctx, dto.SQLQueryRequest{DatasourceID: id, SQL: "   "}); !errors.Is(err, ErrSQLObrigatorio) {
		t.Fatalf("esperado ErrSQLObrigatorio, obtido %v", err)
	}
	if _, err := svc.Execute(ctx, dto.SQLQueryRequest{SQL: "SELECT 1"}); !errors.Is(err, ErrFonteNaoInformada) {
		t.Fatalf("esperado ErrFonteNaoInformada, obtido %v", err)
	}
}

func TestExecuteFonteInexistente(t *testing.T) {
	svc, _ := newTestService(t, newTargetDatabase(t))

	_, err := svc.Execute(context.Background(), dto.SQLQueryRequest{DatasourceID: 999, SQL: "SELECT 1"})

	if !errors.Is(err, datasource.ErrFonteInexistente) {
		t.Fatalf("esperado ErrFonteInexistente, obtido %v", err)
	}
}

func TestExecuteFalhaDeConexao(t *testing.T) {
	svc, id := newTestService(t, filepath.Join(t.TempDir(), "inexistente.db"))

	_, err := svc.Execute(context.Background(), dto.SQLQueryRequest{DatasourceID: id, SQL: "SELECT 1"})

	if !errors.Is(err, ErrConexao) {
		t.Fatalf("esperado ErrConexao, obtido %v", err)
	}
}

func TestListSchemaObjects(t *testing.T) {
	svc, id := newTestService(t, newTargetDatabase(t))

	objects, err := svc.ListSchemaObjects(context.Background(), id)
	if err != nil {
		t.Fatalf("listar objetos: %v", err)
	}

	byName := map[string]string{}
	for _, object := range objects {
		byName[object.Name] = object.Type
	}
	if byName["cliente"] != "table" {
		t.Fatalf("esperado cliente como tabela, obtido %q", byName["cliente"])
	}
	if byName["cliente_ativo"] != "view" {
		t.Fatalf("esperado cliente_ativo como view, obtido %q", byName["cliente_ativo"])
	}
	for name := range byName {
		if strings.HasPrefix(name, "sqlite_") {
			t.Fatalf("objeto interno não deveria ser listado: %s", name)
		}
	}
}

func TestIsResultSetStatement(t *testing.T) {
	comResultado := []string{
		"SELECT 1",
		"  select * from x",
		"WITH t AS (SELECT 1) SELECT * FROM t",
		"-- comentário\nSELECT 1",
		"/* bloco */ SELECT 1",
		"EXPLAIN SELECT 1",
	}
	for _, command := range comResultado {
		if !isResultSetStatement(command) {
			t.Fatalf("deveria ser consulta: %q", command)
		}
	}

	semResultado := []string{
		"UPDATE cliente SET nome = 'A'",
		"INSERT INTO cliente (id) VALUES (9)",
		"DELETE FROM cliente",
		"CREATE TABLE t (id INTEGER)",
		"-- só comentário",
	}
	for _, command := range semResultado {
		if isResultSetStatement(command) {
			t.Fatalf("não deveria ser consulta: %q", command)
		}
	}
}

func TestResolveMaxRowsELimites(t *testing.T) {
	if got := resolveMaxRows(0); got != defaultMaxRows {
		t.Fatalf("esperado padrão %d, obtido %d", defaultMaxRows, got)
	}
	if got := resolveMaxRows(50); got != 50 {
		t.Fatalf("esperado 50, obtido %d", got)
	}
	if got := resolveMaxRows(999999); got != maxRowsCeiling {
		t.Fatalf("esperado teto %d, obtido %d", maxRowsCeiling, got)
	}
	if got := resolveTimeout(0); got != defaultQueryTimeout {
		t.Fatalf("esperado timeout padrão, obtido %v", got)
	}
	if got := resolveTimeout(9999); got != maxQueryTimeout {
		t.Fatalf("esperado teto de timeout, obtido %v", got)
	}
}

func TestNormalizeValueConverteBytes(t *testing.T) {
	if got := normalizeValue([]byte("texto")); got != "texto" {
		t.Fatalf("bytes de texto deveriam virar string, obtido %v", got)
	}
	if got := normalizeValue([]byte{0xFF, 0x00}); got != "0xFF00" {
		t.Fatalf("bytes binários deveriam virar hexadecimal, obtido %v", got)
	}
	if got := normalizeValue(nil); got != nil {
		t.Fatalf("nulo deveria continuar nulo, obtido %v", got)
	}
}
