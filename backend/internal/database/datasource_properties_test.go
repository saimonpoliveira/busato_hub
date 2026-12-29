package database

import (
	"testing"

	"github.com/jmoiron/sqlx"
)

func TestSeedDatasourcePropertiesPreservaAjustes(t *testing.T) {
	db, err := sqlx.Connect("sqlite", "file::memory:")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}
	defer db.Close()

	if err := migrateControl(db); err != nil {
		t.Fatalf("migrar banco de controle: %v", err)
	}

	var sqlserverCount int
	if err := db.Get(&sqlserverCount, `
		SELECT COUNT(*) FROM z_properties_datasource WHERE type = 'sqlserver'
	`); err != nil {
		t.Fatalf("contar propriedades modelo: %v", err)
	}
	if sqlserverCount == 0 {
		t.Fatal("tipo sqlserver deveria ter propriedades modelo semeadas")
	}

	var encrypted int
	if err := db.Get(&encrypted, `
		SELECT encrypted FROM z_properties_datasource WHERE type = 'sqlserver' AND property = 'password'
	`); err != nil {
		t.Fatalf("buscar propriedade password: %v", err)
	}
	if encrypted != 1 {
		t.Fatal("password deveria ser semeada como protegida")
	}

	if _, err := db.Exec(`
		UPDATE z_properties_datasource SET value = '9999' WHERE type = 'sqlserver' AND property = 'port'
	`); err != nil {
		t.Fatalf("ajustar propriedade modelo: %v", err)
	}
	if _, err := db.Exec(`
		DELETE FROM z_properties_datasource WHERE type = 'sqlserver' AND property = 'connection_string'
	`); err != nil {
		t.Fatalf("remover propriedade modelo: %v", err)
	}

	if err := migrateControl(db); err != nil {
		t.Fatalf("migrar banco de controle novamente: %v", err)
	}

	var port string
	if err := db.Get(&port, `
		SELECT value FROM z_properties_datasource WHERE type = 'sqlserver' AND property = 'port'
	`); err != nil {
		t.Fatalf("buscar porta ajustada: %v", err)
	}
	if port != "9999" {
		t.Fatalf("ajuste manual deveria ser preservado, obtido %q", port)
	}

	var removed int
	if err := db.Get(&removed, `
		SELECT COUNT(*) FROM z_properties_datasource WHERE type = 'sqlserver' AND property = 'connection_string'
	`); err != nil {
		t.Fatalf("verificar propriedade removida: %v", err)
	}
	if removed != 0 {
		t.Fatal("propriedade removida manualmente não deveria voltar")
	}
}

func TestSyncDatasourcePropertyProtection(t *testing.T) {
	db, err := sqlx.Connect("sqlite", "file::memory:")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}
	defer db.Close()

	if err := migrateControl(db); err != nil {
		t.Fatalf("migrar banco de controle: %v", err)
	}

	if _, err := db.Exec(`INSERT INTO z_datasource (id, name, type) VALUES (1, 'ERP', 'sqlserver')`); err != nil {
		t.Fatalf("inserir fonte de dados: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO z_datasource_property (datasource_id, property, value, encrypted, from_template) VALUES
			(1, 'password', 'texto puro', 0, 1),
			(1, 'host', 'localhost', 0, 1),
			(1, 'apelido', 'segredo manual', 1, 0)
	`); err != nil {
		t.Fatalf("inserir propriedades: %v", err)
	}

	if err := migrateControl(db); err != nil {
		t.Fatalf("migrar banco de controle novamente: %v", err)
	}

	var encrypted int
	if err := db.Get(&encrypted, `
		SELECT encrypted FROM z_datasource_property WHERE datasource_id = 1 AND property = 'password'
	`); err != nil {
		t.Fatalf("buscar password: %v", err)
	}
	if encrypted != 1 {
		t.Fatal("password vinda do modelo deveria voltar a ser protegida")
	}

	if err := db.Get(&encrypted, `
		SELECT encrypted FROM z_datasource_property WHERE datasource_id = 1 AND property = 'host'
	`); err != nil {
		t.Fatalf("buscar host: %v", err)
	}
	if encrypted != 0 {
		t.Fatal("host não deveria ser marcada como protegida")
	}

	if err := db.Get(&encrypted, `
		SELECT encrypted FROM z_datasource_property WHERE datasource_id = 1 AND property = 'apelido'
	`); err != nil {
		t.Fatalf("buscar propriedade manual: %v", err)
	}
	if encrypted != 1 {
		t.Fatal("propriedade criada manualmente não deveria ser realinhada")
	}
}
