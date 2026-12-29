package database

import (
	"testing"

	"github.com/jmoiron/sqlx"
)

const scriptsLegacySchema = `
CREATE TABLE z_scripts (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	code        VARCHAR(100) NOT NULL,
	description VARCHAR(100) NOT NULL,
	script_text TEXT NOT NULL
);

INSERT INTO z_scripts (code, description, script_text) VALUES ('REQ', 'Requisições', 'SELECT 1');
`

func TestMigrateScriptsTypeAssumeSQL(t *testing.T) {
	db, err := sqlx.Connect("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(scriptsLegacySchema); err != nil {
		t.Fatalf("criar schema legado: %v", err)
	}

	if err := migrateScriptsType(db); err != nil {
		t.Fatalf("migrar z_scripts: %v", err)
	}
	if err := migrateScriptsType(db); err != nil {
		t.Fatalf("migração deveria ser idempotente: %v", err)
	}

	var scriptType string
	if err := db.Get(&scriptType, `SELECT type FROM z_scripts WHERE id = 1`); err != nil {
		t.Fatalf("buscar tipo do script migrado: %v", err)
	}
	if scriptType != "SQL" {
		t.Fatalf("type = %q, want SQL", scriptType)
	}
}
