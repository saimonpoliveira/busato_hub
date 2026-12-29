package auth

import (
	"os"
	"testing"

	erpauth "github.com/busato/hub/backend/internal/auth"
	"github.com/busato/hub/backend/internal/config"
	"github.com/busato/hub/backend/internal/database"
	"github.com/joho/godotenv"
)

// go test ./internal/modules/auth -run TestListSQLLoginsForUser -v
func TestListSQLLoginsForUser(t *testing.T) {
	if os.Getenv("RUN_LOGIN_DIAG") != "1" {
		t.Skip("defina RUN_LOGIN_DIAG=1")
	}
	_ = godotenv.Load("../../.env")

	userID := os.Getenv("DIAG_USER")
	if userID == "" {
		t.Fatal("defina DIAG_USER")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}

	db, err := database.Connect(cfg.Database)
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	user, err := repo.FindByID(t.Context(), userID)
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if user == nil {
		t.Fatalf("usuário não encontrado")
	}

	t.Logf("SUSR ID=%q pwdLen=%d", user.ID, len(user.PWD))
	t.Logf("hash=%v decryptMatch=%v", erpauth.CompareHashedPassword(os.Getenv("DIAG_PASSWORD"), user.PWD), erpauth.CompareDecryptedPassword(os.Getenv("DIAG_PASSWORD"), user.PWD))

	type col struct {
		Name string `db:"COLUMN_NAME"`
		Type string `db:"DATA_TYPE"`
	}
	var cols []col
	if err := db.SelectContext(t.Context(), &cols, `
		SELECT COLUMN_NAME, DATA_TYPE
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_NAME = 'SUSR'
		ORDER BY ORDINAL_POSITION
	`); err != nil {
		t.Fatalf("columns: %v", err)
	}
	for _, c := range cols {
		t.Logf("SUSR column: %s (%s)", c.Name, c.Type)
	}

	type login struct {
		Name string `db:"name"`
		Type string `db:"type_desc"`
	}
	var logins []login
	pattern := "%" + user.ID + "%"
	if err := db.SelectContext(t.Context(), &logins, `
		SELECT name, type_desc
		FROM sys.server_principals
		WHERE name LIKE @p1 OR name LIKE '%ADM%' OR name LIKE '%SISTEMAS%'
		ORDER BY name
	`, pattern); err != nil {
		t.Fatalf("logins: %v", err)
	}
	for _, l := range logins {
		t.Logf("SQL login: %s (%s)", l.Name, l.Type)
	}
}
