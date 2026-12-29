package database

import (
	"testing"

	"github.com/busato/hub/backend/internal/config"
	"github.com/microsoft/go-mssqldb/msdsn"
)

func TestSQLServerDSNParsesSpecialPasswordCharacters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		password string
		user     string
	}{
		{name: "at sign", password: "p@ss5781", user: "test.user"},
		{name: "dollar sign", password: "pass$word", user: "test.user"},
		{name: "semicolon", password: "pass;word", user: "test.user"},
		{name: "mixed", password: "P@$$w0rd;#1", user: "db.user"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dsn := buildSQLServerDSN(config.DatabaseConfig{
				Host:            "10.0.110.238",
				Port:            1433,
				User:            tc.user,
				Password:        tc.password,
				Name:            "PSGATESTE",
				Encrypt:         "disable",
				TrustServerCert: true,
			})

			parsed, err := msdsn.Parse(dsn)
			if err != nil {
				t.Fatalf("msdsn.Parse: %v\ndsn=%q", err, dsn)
			}
			if parsed.User != tc.user {
				t.Fatalf("user = %q, want %q", parsed.User, tc.user)
			}
			if parsed.Password != tc.password {
				t.Fatalf("password = %q, want %q", parsed.Password, tc.password)
			}
		})
	}
}
