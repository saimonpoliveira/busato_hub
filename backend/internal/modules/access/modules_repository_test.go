package access

import (
	"context"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func TestListModulesAllowsScreenInMultipleModules(t *testing.T) {
	db, err := sqlx.Connect("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.Exec(testControlSchema + `
		CREATE TABLE app_modules (
			id         INTEGER NOT NULL PRIMARY KEY,
			code       TEXT NOT NULL UNIQUE,
			nome       TEXT NOT NULL,
			sort_order INTEGER NOT NULL DEFAULT 0
		);
		CREATE TABLE app_module_screens (
			module_id  INTEGER NOT NULL,
			screen_id  INTEGER NOT NULL,
			sort_order INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (module_id, screen_id),
			FOREIGN KEY (module_id) REFERENCES app_modules(id) ON DELETE CASCADE,
			FOREIGN KEY (screen_id) REFERENCES app_screens(id) ON DELETE CASCADE
		);
		INSERT INTO app_screens (id, code, modulo, nome) VALUES
			(2, '/erp/requisicao', 0, 'Requisição');
		INSERT INTO app_modules (id, code, nome, sort_order) VALUES
			(1, 'compras', 'Compras', 1),
			(2, 'financeiro', 'Financeiro', 2);
		INSERT INTO app_module_screens (module_id, screen_id, sort_order) VALUES
			(1, 2, 1),
			(2, 2, 1);
	`); err != nil {
		t.Fatalf("preparar módulos: %v", err)
	}

	modules, err := NewRepository(db).ListModules(context.Background())
	if err != nil {
		t.Fatalf("ListModules: %v", err)
	}
	if len(modules) != 2 {
		t.Fatalf("módulos = %d, want 2", len(modules))
	}
	if modules[0].Code != "compras" || modules[1].Code != "financeiro" {
		t.Fatalf("códigos = %s, %s", modules[0].Code, modules[1].Code)
	}
	if len(modules[0].Screens) != 1 || len(modules[1].Screens) != 1 {
		t.Fatalf("telas = %d e %d, want 1 em cada módulo", len(modules[0].Screens), len(modules[1].Screens))
	}
	if modules[0].Screens[0].Code != "/erp/requisicao" || modules[1].Screens[0].Code != "/erp/requisicao" {
		t.Fatalf("a mesma tela deveria aparecer em Compras e Financeiro")
	}
}
