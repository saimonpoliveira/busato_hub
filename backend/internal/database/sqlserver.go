package database

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/busato/hub/backend/internal/config"
	"github.com/jmoiron/sqlx"
)

func connectSQLServer(cfg config.DatabaseConfig, migrate bool) (*sqlx.DB, error) {
	dsn := buildSQLServerDSN(cfg)

	db, err := sqlx.Connect("sqlserver", dsn)
	if err != nil {
		return nil, fmt.Errorf("conectar SQL Server: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	if migrate {
		if err := migrateSQLServer(db); err != nil {
			_ = db.Close()
			return nil, err
		}
	}

	return db, nil
}

func buildSQLServerDSN(cfg config.DatabaseConfig) string {
	server := cfg.Host
	if cfg.Port > 0 && !strings.Contains(cfg.Host, `\`) && !strings.Contains(cfg.Host, ",") {
		server = fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	}

	query := url.Values{}
	query.Set("database", cfg.Name)
	query.Set("encrypt", cfg.Encrypt)
	if cfg.TrustServerCert {
		query.Set("TrustServerCertificate", "true")
	}

	u := &url.URL{
		Scheme:   "sqlserver",
		User:     url.UserPassword(cfg.User, cfg.Password),
		Host:     server,
		RawQuery: query.Encode(),
	}
	return u.String()
}
