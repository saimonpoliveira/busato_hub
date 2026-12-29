package database

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

type appScreenSeed struct {
	id     int
	code   string
	modulo int
	nome   string
}

var appScreenSeeds = []appScreenSeed{
	{id: 1, code: "/", modulo: 0, nome: "In\u00edcio"},
	{id: 2, code: "/erp/requisicao", modulo: 0, nome: "Requisi\u00e7\u00e3o"},
	{id: 3, code: "/erp/requisicao_beta", modulo: 0, nome: "Requisi\u00e7\u00e3o (Beta)"},
	{id: 4, code: "/erp/requisicao_ajuste_financeiro", modulo: 0, nome: "Requisi\u00e7\u00e3o (Ajuste Financeiro)"},
	{id: 5, code: "/erp/consultas", modulo: 0, nome: "Consultas ERP"},
	{id: 6, code: "/configuracoes", modulo: 0, nome: "Prefer\u00eancias"},
	{id: 7, code: "/configuracoes/usuarios-erp", modulo: 0, nome: "Usu\u00e1rios do ERP"},
	{id: 8, code: "/configuracoes/scripts", modulo: 0, nome: "Scripts"},
	{id: 9, code: "/configuracoes/fontes-dados", modulo: 0, nome: "Fontes de Dados"},
	{id: 10, code: "/configuracoes/consultas-sql", modulo: 0, nome: "Consultas SQL"},
	{id: 11, code: "/configuracoes/visoes-dados", modulo: 0, nome: "Vis\u00f5es de Dados"},
	{id: 12, code: "/configuracoes/cards", modulo: 0, nome: "Cards"},
	{id: 13, code: "/configuracoes/dashboards", modulo: 0, nome: "Dashboards"},
	{id: 14, code: "/dashboards", modulo: 0, nome: "Pain\u00e9is"},
	{id: 15, code: "/monitor-dfe/certificados", modulo: 0, nome: "Certificado"},
	{id: 16, code: "/monitor-dfe/empresas", modulo: 0, nome: "Empresas"},
	{id: 17, code: "/monitor-dfe/consulta", modulo: 0, nome: "Consulta DF-e"},
	{id: 18, code: "/estoque/consulta-multi-empresa", modulo: 0, nome: "Consulta estoque multi-empresa"},
}

func migrateAppScreensSchema(db *sqlx.DB) error {
	var hasCode int
	if err := db.Get(&hasCode, `
		SELECT COUNT(*) FROM pragma_table_info('app_screens') WHERE name = 'code'
	`); err != nil {
		return fmt.Errorf("verificar coluna code em app_screens: %w", err)
	}
	if hasCode > 0 {
		return nil
	}

	tx, err := db.Beginx()
	if err != nil {
		return fmt.Errorf("iniciar migração de app_screens: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	if _, err := tx.Exec(`
		CREATE TABLE app_screens_new (
			id     INTEGER NOT NULL PRIMARY KEY,
			code   TEXT NOT NULL UNIQUE,
			modulo INTEGER NOT NULL DEFAULT 0,
			nome   TEXT NOT NULL
		)
	`); err != nil {
		return fmt.Errorf("criar app_screens_new: %w", err)
	}

	for _, screen := range appScreenSeeds {
		displayName := screen.nome
		var existingName sql.NullString
		if err := tx.Get(&existingName, `
			SELECT nome FROM app_screens WHERE TRIM(id) = ?
		`, screen.code); err == nil && existingName.Valid && strings.TrimSpace(existingName.String) != "" {
			displayName = existingName.String
		}

		if _, err := tx.Exec(`
			INSERT INTO app_screens_new (id, code, modulo, nome)
			VALUES (?, ?, ?, ?)
		`, screen.id, screen.code, screen.modulo, displayName); err != nil {
			return fmt.Errorf("migrar tela %q: %w", screen.code, err)
		}
	}

	if _, err := tx.Exec(`
		CREATE TABLE user_screen_access_new (
			user_id    TEXT NOT NULL,
			screen_id  INTEGER NOT NULL,
			updated_at TEXT NOT NULL DEFAULT (datetime('now')),
			PRIMARY KEY (user_id, screen_id),
			FOREIGN KEY (screen_id) REFERENCES app_screens_new(id) ON DELETE CASCADE
		)
	`); err != nil {
		return fmt.Errorf("criar user_screen_access_new: %w", err)
	}

	if _, err := tx.Exec(`
		INSERT INTO user_screen_access_new (user_id, screen_id, updated_at)
		SELECT usa.user_id, asn.id, usa.updated_at
		FROM user_screen_access usa
		INNER JOIN app_screens_new asn ON asn.code = TRIM(usa.screen_id)
	`); err != nil {
		return fmt.Errorf("migrar user_screen_access: %w", err)
	}

	if _, err := tx.Exec(`DROP TABLE user_screen_access`); err != nil {
		return fmt.Errorf("remover user_screen_access legado: %w", err)
	}
	if _, err := tx.Exec(`DROP TABLE app_screens`); err != nil {
		return fmt.Errorf("remover app_screens legado: %w", err)
	}
	if _, err := tx.Exec(`ALTER TABLE app_screens_new RENAME TO app_screens`); err != nil {
		return fmt.Errorf("renomear app_screens_new: %w", err)
	}
	if _, err := tx.Exec(`ALTER TABLE user_screen_access_new RENAME TO user_screen_access`); err != nil {
		return fmt.Errorf("renomear user_screen_access_new: %w", err)
	}
	if _, err := tx.Exec(`CREATE INDEX IF NOT EXISTS idx_user_screen_access_user_id ON user_screen_access(user_id)`); err != nil {
		return fmt.Errorf("recriar índice user_screen_access: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("confirmar migração de app_screens: %w", err)
	}
	return nil
}

func seedAppScreens(db *sqlx.DB) error {
	for _, screen := range appScreenSeeds {
		if _, err := db.Exec(`
			INSERT INTO app_screens (id, code, modulo, nome)
			VALUES (?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET
				code = excluded.code,
				modulo = excluded.modulo,
				nome = excluded.nome
		`, screen.id, screen.code, screen.modulo, screen.nome); err != nil {
			return fmt.Errorf("semear tela %q: %w", screen.code, err)
		}
	}
	return nil
}
