package database

import (
	"testing"

	"github.com/jmoiron/sqlx"
)

func TestMigrateAppScreensSchemaFromLegacy(t *testing.T) {
	db, err := sqlx.Connect("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`
		CREATE TABLE app_screens (
			id TEXT NOT NULL PRIMARY KEY,
			modulo INTEGER NOT NULL DEFAULT 0,
			nome TEXT NOT NULL
		);
		CREATE TABLE user_screen_access (
			user_id TEXT NOT NULL,
			screen_id TEXT NOT NULL,
			updated_at TEXT NOT NULL DEFAULT (datetime('now')),
			PRIMARY KEY (user_id, screen_id)
		);
		INSERT INTO app_screens (id, modulo, nome) VALUES ('/', 0, 'Início');
		INSERT INTO app_screens (id, modulo, nome) VALUES ('/erp/requisicao', 0, 'Requisição');
		INSERT INTO user_screen_access (user_id, screen_id) VALUES ('PSW', '/');
		INSERT INTO user_screen_access (user_id, screen_id) VALUES ('PSW', '/erp/requisicao');
	`); err != nil {
		t.Fatalf("criar schema legado: %v", err)
	}

	if err := migrateAppScreensSchema(db); err != nil {
		t.Fatalf("migrateAppScreensSchema: %v", err)
	}

	var id int
	var code string
	if err := db.Get(&code, `SELECT code FROM app_screens WHERE id = 2`); err != nil {
		t.Fatalf("select screen: %v", err)
	}
	if code != "/erp/requisicao" {
		t.Fatalf("code = %q, want /erp/requisicao", code)
	}

	if err := db.Get(&id, `
		SELECT screen_id FROM user_screen_access
		WHERE user_id = 'PSW' AND screen_id = 2
	`); err != nil {
		t.Fatalf("permissão migrada: %v", err)
	}
}
