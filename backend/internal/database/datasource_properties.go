package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

type datasourcePropertySeed struct {
	dsType    string
	property  string
	value     string
	encrypted bool
}

// Propriedades sugeridas por tipo de fonte de dados. Só são semeadas para tipos que
// ainda não têm nenhuma propriedade cadastrada, para não desfazer ajustes manuais.
var datasourcePropertySeeds = []datasourcePropertySeed{
	{dsType: "sqlite", property: "path"},
	{dsType: "sqlite", property: "timeout_seconds", value: "30"},

	{dsType: "postgres", property: "host", value: "localhost"},
	{dsType: "postgres", property: "port", value: "5432"},
	{dsType: "postgres", property: "database_name"},
	{dsType: "postgres", property: "username"},
	{dsType: "postgres", property: "password", encrypted: true},
	{dsType: "postgres", property: "connection_string"},
	{dsType: "postgres", property: "timeout_seconds", value: "30"},

	{dsType: "sqlserver", property: "host", value: "localhost"},
	{dsType: "sqlserver", property: "port", value: "1433"},
	{dsType: "sqlserver", property: "database_name"},
	{dsType: "sqlserver", property: "username"},
	{dsType: "sqlserver", property: "password", encrypted: true},
	{dsType: "sqlserver", property: "connection_string"},
	{dsType: "sqlserver", property: "timeout_seconds", value: "30"},

	{dsType: "oracle", property: "host", value: "localhost"},
	{dsType: "oracle", property: "port", value: "1521"},
	{dsType: "oracle", property: "service_name"},
	{dsType: "oracle", property: "username"},
	{dsType: "oracle", property: "password", encrypted: true},
	{dsType: "oracle", property: "connection_string"},
	{dsType: "oracle", property: "timeout_seconds", value: "30"},

	{dsType: "firebird", property: "host", value: "localhost"},
	{dsType: "firebird", property: "port", value: "3050"},
	{dsType: "firebird", property: "database_name"},
	{dsType: "firebird", property: "username"},
	{dsType: "firebird", property: "password", encrypted: true},
	{dsType: "firebird", property: "connection_string"},
	{dsType: "firebird", property: "timeout_seconds", value: "30"},

	{dsType: "csv", property: "path"},
	{dsType: "csv", property: "delimiter", value: ";"},
	{dsType: "csv", property: "encoding", value: "UTF-8"},
	{dsType: "csv", property: "has_header", value: "true"},

	{dsType: "excel", property: "path"},
	{dsType: "excel", property: "sheet"},
	{dsType: "excel", property: "has_header", value: "true"},

	{dsType: "json", property: "path"},
	{dsType: "json", property: "encoding", value: "UTF-8"},
	{dsType: "json", property: "root_element"},
}

// migrateDatasourcePropertyOrigin acrescenta from_template em bases criadas antes da
// coluna existir e marca as propriedades que vieram do modelo do tipo da fonte.
func migrateDatasourcePropertyOrigin(db *sqlx.DB) error {
	var hasColumn int
	if err := db.Get(&hasColumn, `
		SELECT COUNT(*) FROM pragma_table_info('z_datasource_property') WHERE name = 'from_template'
	`); err != nil {
		return fmt.Errorf("verificar coluna from_template: %w", err)
	}
	if hasColumn > 0 {
		return nil
	}

	if _, err := db.Exec(`
		ALTER TABLE z_datasource_property ADD COLUMN from_template INTEGER NOT NULL DEFAULT 0
	`); err != nil {
		return fmt.Errorf("acrescentar coluna from_template: %w", err)
	}

	if _, err := db.Exec(`
		UPDATE z_datasource_property
		SET from_template = 1
		WHERE EXISTS (
			SELECT 1
			FROM z_datasource d
			INNER JOIN z_properties_datasource p ON p.type = d.type
			WHERE d.id = z_datasource_property.datasource_id
			  AND p.property = z_datasource_property.property
		)
	`); err != nil {
		return fmt.Errorf("marcar propriedades vindas do modelo: %w", err)
	}

	return nil
}

// syncDatasourcePropertyProtection realinha o flag encrypted das propriedades vindas do
// modelo, que é a fonte da verdade para elas. Corrige linhas gravadas antes da proteção
// existir e reflete mudanças feitas em z_properties_datasource.
func syncDatasourcePropertyProtection(db *sqlx.DB) error {
	if _, err := db.Exec(`
		UPDATE z_datasource_property
		SET encrypted = (
			SELECT t.encrypted
			FROM z_properties_datasource t
			INNER JOIN z_datasource d ON d.id = z_datasource_property.datasource_id
			WHERE t.type = d.type AND t.property = z_datasource_property.property
		)
		WHERE from_template = 1
		  AND EXISTS (
			SELECT 1
			FROM z_properties_datasource t
			INNER JOIN z_datasource d ON d.id = z_datasource_property.datasource_id
			WHERE t.type = d.type
			  AND t.property = z_datasource_property.property
			  AND t.encrypted <> z_datasource_property.encrypted
		  )
	`); err != nil {
		return fmt.Errorf("realinhar proteção das propriedades do modelo: %w", err)
	}
	return nil
}

func seedDatasourceProperties(db *sqlx.DB) error {
	var configuredTypes []string
	if err := db.Select(&configuredTypes, `SELECT DISTINCT type FROM z_properties_datasource`); err != nil {
		return fmt.Errorf("listar tipos com propriedades modelo: %w", err)
	}

	configured := make(map[string]bool, len(configuredTypes))
	for _, dsType := range configuredTypes {
		configured[dsType] = true
	}

	for _, seed := range datasourcePropertySeeds {
		if configured[seed.dsType] {
			continue
		}

		encrypted := 0
		if seed.encrypted {
			encrypted = 1
		}

		if _, err := db.Exec(`
			INSERT INTO z_properties_datasource (type, property, value, encrypted)
			VALUES (?, ?, ?, ?)
			ON CONFLICT(type, property) DO NOTHING
		`, seed.dsType, seed.property, seed.value, encrypted); err != nil {
			return fmt.Errorf("semear propriedade %q do tipo %q: %w", seed.property, seed.dsType, err)
		}
	}
	return nil
}
