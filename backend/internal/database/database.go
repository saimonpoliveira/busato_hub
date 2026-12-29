package database

import (
	"fmt"

	"github.com/busato/hub/backend/internal/config"
	"github.com/jmoiron/sqlx"

	_ "github.com/lib/pq"
	_ "github.com/microsoft/go-mssqldb"
)

func Connect(cfg config.DatabaseConfig) (*sqlx.DB, error) {
	switch cfg.Driver {
	case "sqlserver":
		return connectSQLServer(cfg, true)
	case "postgres":
		return connectPostgres(cfg)
	default:
		return nil, fmt.Errorf("driver de banco não suportado: %s", cfg.Driver)
	}
}

// ConnectForUser abre conexão com as credenciais do usuário autenticado.
func ConnectForUser(base config.DatabaseConfig, userID, password string) (*sqlx.DB, error) {
	cfg := base
	cfg.User = userID
	cfg.Password = password

	switch cfg.Driver {
	case "sqlserver":
		return connectSQLServer(cfg, false)
	case "postgres":
		return connectPostgres(cfg)
	default:
		return nil, fmt.Errorf("driver de banco não suportado: %s", cfg.Driver)
	}
}
