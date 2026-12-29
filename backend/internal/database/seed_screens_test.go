package database

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/joho/godotenv"

	"github.com/busato/hub/backend/internal/config"
)

// go test ./internal/database -run TestReseedControlAppScreens -v
func TestReseedControlAppScreens(t *testing.T) {
	if os.Getenv("RESEED_CONTROL_SCREENS") != "1" {
		t.Skip("defina RESEED_CONTROL_SCREENS=1 para executar")
	}

	_ = godotenv.Load("../../.env")
	_ = godotenv.Load(".env")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}

	dbPath := cfg.ControlDB.Path
	if !filepath.IsAbs(dbPath) {
		dbPath = filepath.Join("..", "..", dbPath)
	}

	db, err := ConnectControl(dbPath)
	if err != nil {
		t.Fatalf("connect control: %v", err)
	}
	defer db.Close()

	var nome string
	if err := db.Get(&nome, `SELECT nome FROM app_screens WHERE code = '/configuracoes'`); err != nil {
		t.Fatalf("select: %v", err)
	}
	if nome != "Prefer\u00eancias" {
		t.Fatalf("nome = %q, want Preferências", nome)
	}
}
