package database

import (
	"testing"

	"github.com/jmoiron/sqlx"
)

const dataviewLegacySchema = `
CREATE TABLE z_dataview (
	id   INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT NOT NULL,
	name TEXT NOT NULL,
	type TEXT NOT NULL
);

CREATE UNIQUE INDEX z_dataview_code_key ON z_dataview(code);

INSERT INTO z_dataview (code, name, type) VALUES ('DV_PRODUCTS', 'Produtos', 'PIPELINE');
`

func TestMigrateDataViewDropCodePreservaRegistros(t *testing.T) {
	db, err := sqlx.Connect("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(dataviewLegacySchema); err != nil {
		t.Fatalf("criar schema legado: %v", err)
	}

	if err := migrateDataViewDropCode(db); err != nil {
		t.Fatalf("migrar z_dataview: %v", err)
	}
	if err := migrateDataViewDropCode(db); err != nil {
		t.Fatalf("migração deveria ser idempotente: %v", err)
	}

	var hasColumn int
	if err := db.Get(&hasColumn, `
		SELECT COUNT(*) FROM pragma_table_info('z_dataview') WHERE name = 'code'
	`); err != nil {
		t.Fatalf("verificar coluna code: %v", err)
	}
	if hasColumn != 0 {
		t.Fatalf("coluna code deveria ter sido removida")
	}

	var name string
	if err := db.Get(&name, `SELECT name FROM z_dataview WHERE id = 1`); err != nil {
		t.Fatalf("buscar visão migrada: %v", err)
	}
	if name != "Produtos" {
		t.Fatalf("name = %q, want Produtos", name)
	}
}

const dataviewStepLegacySchema = `
CREATE TABLE z_dataview_step (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	dataview_id INTEGER NOT NULL,
	step_order  INTEGER NOT NULL DEFAULT 1,
	name        TEXT NOT NULL,
	step_type   TEXT NOT NULL,
	config      TEXT,
	enabled     INTEGER NOT NULL DEFAULT 1
);

INSERT INTO z_dataview_step (dataview_id, name, step_type, config)
VALUES (1, 'Filtrar', 'FILTER', '{"input":"pedidos"}');
`

func TestMigrateDataViewStepColumnsTrocaConfigPorColunas(t *testing.T) {
	db, err := sqlx.Connect("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(dataviewStepLegacySchema); err != nil {
		t.Fatalf("criar schema legado: %v", err)
	}

	if err := migrateDataViewStepColumns(db); err != nil {
		t.Fatalf("migrar z_dataview_step: %v", err)
	}
	if err := migrateDataViewStepColumns(db); err != nil {
		t.Fatalf("migração deveria ser idempotente: %v", err)
	}

	for _, column := range stepColumns {
		has, err := columnExists(db, "z_dataview_step", column.name)
		if err != nil {
			t.Fatalf("verificar coluna %s: %v", column.name, err)
		}
		if !has {
			t.Fatalf("coluna %s deveria existir", column.name)
		}
	}

	hasConfig, err := columnExists(db, "z_dataview_step", "config")
	if err != nil {
		t.Fatalf("verificar coluna config: %v", err)
	}
	if hasConfig {
		t.Fatalf("coluna config deveria ter sido removida")
	}

	var name string
	if err := db.Get(&name, `SELECT name FROM z_dataview_step WHERE id = 1`); err != nil {
		t.Fatalf("buscar etapa migrada: %v", err)
	}
	if name != "Filtrar" {
		t.Fatalf("name = %q, want Filtrar", name)
	}
}
