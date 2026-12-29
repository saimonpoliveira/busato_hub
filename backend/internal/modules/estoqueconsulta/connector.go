package estoqueconsulta

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/config"
	"github.com/busato/hub/backend/internal/database"
	"github.com/jmoiron/sqlx"
)

type biConnection struct {
	db     *sqlx.DB
	own    bool
	from   string
	redact string
}

func (c *biConnection) Close() {
	if c == nil || !c.own || c.db == nil {
		return
	}
	_ = c.db.Close()
}

func (c *biConnection) redactMessage(message string) string {
	if c == nil || c.redact == "" || message == "" {
		return message
	}
	return strings.ReplaceAll(message, c.redact, "****")
}

func qualifiedView(databaseName string, direct bool) string {
	if direct {
		return fmt.Sprintf("dbo.%s", viewName)
	}
	return fmt.Sprintf("[%s].dbo.%s", databaseName, viewName)
}

func openBIConnection(ctx context.Context, base config.DatabaseConfig, estoque config.EstoqueConsultaConfig, userDB *sqlx.DB) (*biConnection, error) {
	dbName := strings.TrimSpace(estoque.DatabaseName)
	if dbName == "" {
		dbName = "PSGA_BI"
	}
	viewFrom := qualifiedView(dbName, false)

	if userDB != nil {
		if err := probeView(ctx, userDB, viewFrom); err == nil {
			return &biConnection{db: userDB, own: false, from: viewFrom}, nil
		} else if !acessoNegado(err) && !viewAusente(err) {
			return nil, err
		}
	}

	return openBIFallback(ctx, base, estoque, dbName)
}

func openBIFallback(ctx context.Context, base config.DatabaseConfig, estoque config.EstoqueConsultaConfig, dbName string) (*biConnection, error) {
	fallbackUser := strings.TrimSpace(estoque.FallbackUser)
	if fallbackUser == "" {
		fallbackUser = "SA"
	}
	if strings.TrimSpace(estoque.FallbackPassword) == "" {
		return nil, ErrSemConexaoBI
	}

	cfg := base
	cfg.Name = dbName
	cfg.User = fallbackUser
	cfg.Password = estoque.FallbackPassword

	db, err := database.ConnectForUser(cfg, fallbackUser, estoque.FallbackPassword)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSemConexaoBI, redactPassword(err.Error(), estoque.FallbackPassword))
	}
	viewFrom := qualifiedView(dbName, true)
	if err := probeView(ctx, db, viewFrom); err != nil {
		_ = db.Close()
		if viewAusente(err) {
			return nil, ErrViewAusente
		}
		return nil, fmt.Errorf("%w: %v", ErrSemConexaoBI, redactPassword(err.Error(), estoque.FallbackPassword))
	}
	return &biConnection{
		db:     db,
		own:    true,
		from:   viewFrom,
		redact: estoque.FallbackPassword,
	}, nil
}

func probeView(ctx context.Context, db *sqlx.DB, viewFrom string) error {
	var dummy string
	query := fmt.Sprintf(`SELECT TOP 1 RTRIM(ISNULL(CPRODUTOS, '')) FROM %s`, viewFrom)
	if err := db.GetContext(ctx, &dummy, query); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	return nil
}

func redactPassword(message, password string) string {
	if password == "" {
		return message
	}
	return strings.ReplaceAll(message, password, "****")
}
