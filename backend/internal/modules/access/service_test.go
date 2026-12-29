package access

import (
	"context"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

const testControlSchema = `
CREATE TABLE app_screens (
	id     INTEGER NOT NULL PRIMARY KEY,
	code   TEXT NOT NULL UNIQUE,
	modulo INTEGER NOT NULL DEFAULT 0,
	nome   TEXT NOT NULL
);

CREATE TABLE user_screen_access (
	user_id    TEXT NOT NULL,
	screen_id  INTEGER NOT NULL,
	updated_at TEXT NOT NULL DEFAULT (datetime('now')),
	PRIMARY KEY (user_id, screen_id),
	FOREIGN KEY (screen_id) REFERENCES app_screens(id) ON DELETE CASCADE
);

CREATE TABLE user_screen_policy (
	user_id     TEXT NOT NULL PRIMARY KEY,
	configured  INTEGER NOT NULL DEFAULT 0,
	updated_at  TEXT NOT NULL DEFAULT (datetime('now'))
);
`

func setupAccessTestDB(t *testing.T) *sqlx.DB {
	t.Helper()

	db, err := sqlx.Connect("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}

	if _, err := db.Exec(testControlSchema); err != nil {
		t.Fatalf("criar schema: %v", err)
	}

	screens := []struct {
		id   int
		code string
		nome string
	}{
		{id: 1, code: "/", nome: "In\u00edcio"},
		{id: 2, code: "/erp/requisicao", nome: "Requisi\u00e7\u00e3o"},
		{id: 18, code: "/estoque/consulta-multi-empresa", nome: "Estoque multi-empresa"},
	}
	for _, screen := range screens {
		if _, err := db.Exec(`INSERT INTO app_screens (id, code, modulo, nome) VALUES (?, ?, 0, ?)`, screen.id, screen.code, screen.nome); err != nil {
			t.Fatalf("inserir tela: %v", err)
		}
	}

	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestGetUserAccessWithoutRowsIncludesEstoque(t *testing.T) {
	db := setupAccessTestDB(t)
	service := NewService(NewRepository(db))

	access, err := service.GetUserAccess(context.Background(), "ADM.SISTEMAS")
	if err != nil {
		t.Fatalf("GetUserAccess: %v", err)
	}
	if !access.Restricted {
		t.Fatalf("usuário sem registros deveria ser restrito")
	}
	if len(access.ScreenIDs) != 1 || access.ScreenIDs[0] != EstoqueScreenID {
		t.Fatalf("screen_ids = %v, want [%d]", access.ScreenIDs, EstoqueScreenID)
	}
	if len(access.ScreenCodes) != 1 || access.ScreenCodes[0] != EstoqueScreenCode {
		t.Fatalf("screen_codes = %v, want [%q]", access.ScreenCodes, EstoqueScreenCode)
	}
}

func TestSetUserAccessPersistsScreens(t *testing.T) {
	db := setupAccessTestDB(t)
	service := NewService(NewRepository(db))
	ctx := context.Background()

	if err := service.SetUserAccess(ctx, "test.user", []int{1, 2}); err != nil {
		t.Fatalf("SetUserAccess: %v", err)
	}

	access, err := service.GetUserAccess(ctx, "test.user")
	if err != nil {
		t.Fatalf("GetUserAccess: %v", err)
	}
	if !access.Restricted {
		t.Fatalf("acesso deve continuar restrito às telas liberadas")
	}
	if len(access.ScreenIDs) != 2 {
		t.Fatalf("screen_ids = %v, want 2", access.ScreenIDs)
	}
	if len(access.ScreenCodes) != 2 || access.ScreenCodes[1] != "/erp/requisicao" {
		t.Fatalf("screen_codes = %v, want rotas liberadas", access.ScreenCodes)
	}
}

func TestSetUserAccessAllowsHidingHome(t *testing.T) {
	db := setupAccessTestDB(t)
	service := NewService(NewRepository(db))
	ctx := context.Background()

	if err := service.SetUserAccess(ctx, "test.user", []int{2}); err != nil {
		t.Fatalf("SetUserAccess: %v", err)
	}

	access, err := service.GetUserAccess(ctx, "test.user")
	if err != nil {
		t.Fatalf("GetUserAccess: %v", err)
	}
	if len(access.ScreenIDs) != 1 || access.ScreenIDs[0] != 2 {
		t.Fatalf("screen_ids = %v, want [2]", access.ScreenIDs)
	}
	if len(access.ScreenCodes) != 1 || access.ScreenCodes[0] != "/erp/requisicao" {
		t.Fatalf("screen_codes = %v, want [/erp/requisicao]", access.ScreenCodes)
	}
}

func TestGetUserAccessIsCaseInsensitive(t *testing.T) {
	db := setupAccessTestDB(t)
	service := NewService(NewRepository(db))
	ctx := context.Background()

	if err := service.SetUserAccess(ctx, "Test.User", []int{2}); err != nil {
		t.Fatalf("SetUserAccess: %v", err)
	}

	access, err := service.GetUserAccess(ctx, "test.user")
	if err != nil {
		t.Fatalf("GetUserAccess: %v", err)
	}
	if len(access.ScreenIDs) != 1 || access.ScreenIDs[0] != 2 {
		t.Fatalf("screen_ids = %v, want [2]", access.ScreenIDs)
	}
}
