package auth

import (
	"os"
	"testing"

	erpauth "github.com/busato/hub/backend/internal/auth"
	"github.com/busato/hub/backend/internal/config"
	"github.com/busato/hub/backend/internal/database"
	"github.com/joho/godotenv"
)

// go test ./internal/modules/auth -run TestLoginDiagnostics -v
func TestLoginDiagnostics(t *testing.T) {
	if os.Getenv("RUN_LOGIN_DIAG") != "1" {
		t.Skip("defina RUN_LOGIN_DIAG=1 para executar")
	}

	_ = godotenv.Load("../../.env")

	userID := os.Getenv("DIAG_USER")
	password := os.Getenv("DIAG_PASSWORD")
	if userID == "" || password == "" {
		t.Fatal("defina DIAG_USER e DIAG_PASSWORD")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}

	db, err := database.Connect(cfg.Database)
	if err != nil {
		t.Fatalf("bootstrap db: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	user, err := repo.FindByID(t.Context(), userID)
	if err != nil {
		t.Fatalf("find user: %v", err)
	}
	if user == nil {
		t.Fatalf("usuário %q não encontrado em SUSR", userID)
	}

	t.Logf("SUSR ID: %q", user.ID)
	t.Logf("PWD length: %d", len(user.PWD))
	t.Logf("hash match: %v", erpauth.CompareHashedPassword(password, user.PWD))
	t.Logf("decrypt match: %v", erpauth.CompareDecryptedPassword(password, user.PWD))
	t.Logf("verify: %v", erpauth.VerifyPassword(password, user.PWD))

	userDB, err := database.ConnectForUser(cfg.Database, user.ID, password)
	if err != nil {
		t.Logf("sql connect com SUSR.ID falhou: %v", err)
	} else {
		userDB.Close()
		t.Log("sql connect com SUSR.ID ok")
	}

	userDB, err = database.ConnectForUser(cfg.Database, userID, password)
	if err != nil {
		t.Logf("sql connect com login id falhou: %v", err)
	} else {
		userDB.Close()
		t.Log("sql connect com login id ok")
	}

	if decrypted := erpauth.DecryptDBPassword(user.PWD); decrypted != "" {
		userDB, err = database.ConnectForUser(cfg.Database, user.ID, decrypted)
		if err != nil {
			t.Logf("sql connect com senha descriptografada falhou: %v", err)
		} else {
			userDB.Close()
			t.Log("sql connect com senha descriptografada ok")
		}
	}
}
