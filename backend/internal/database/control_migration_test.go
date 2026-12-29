package database

import (
	"testing"

	"github.com/jmoiron/sqlx"
)

func TestControlMigrationWithoutStaging(t *testing.T) {
	db, err := sqlx.Connect("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(stagingPIReqParTableLegacy); err != nil {
		t.Fatalf("criar staging legado: %v", err)
	}

	if err := migrateControl(db); err != nil {
		t.Fatalf("migrar banco de controle: %v", err)
	}

	var count int
	err = db.Get(&count, `
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'table' AND name = 'STAGING_PIREQPAR'
	`)
	if err != nil {
		t.Fatalf("verificar staging: %v", err)
	}
	if count != 0 {
		t.Fatalf("STAGING_PIREQPAR deveria ter sido removida do controle")
	}

	err = db.Get(&count, `
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'table' AND name = 'user_preferences'
	`)
	if err != nil {
		t.Fatalf("verificar user_preferences: %v", err)
	}
	if count != 1 {
		t.Fatalf("user_preferences deveria existir")
	}

	for _, table := range []string{"app_screens", "app_modules", "app_module_screens", "user_screen_access", "user_screen_policy", "z_scripts", "z_datasource", "z_datasource_property", "z_properties_datasource", "z_dataview", "z_dataview_step", "z_dataview_step_field", "z_dataview_step_condition", "z_card", "z_dashboard", "z_widget", "z_dfe_certificate", "z_dfe_empresa", "z_dfe_produtor", "z_dfe_empresa_certificado", "z_dfe_produtor_certificado"} {
		err = db.Get(&count, `
			SELECT COUNT(*) FROM sqlite_master
			WHERE type = 'table' AND name = ?
		`, table)
		if err != nil {
			t.Fatalf("verificar %s: %v", table, err)
		}
		if count != 1 {
			t.Fatalf("%s deveria existir", table)
		}
	}

	var screenCount int
	if err := db.Get(&screenCount, `SELECT COUNT(*) FROM app_screens`); err != nil {
		t.Fatalf("contar app_screens: %v", err)
	}
	if screenCount < 1 {
		t.Fatalf("app_screens deveria ter registros semeados")
	}

	var principalScreens int
	if err := db.Get(&principalScreens, `
		SELECT COUNT(*)
		FROM app_module_screens ms
		INNER JOIN app_modules m ON m.id = ms.module_id
		INNER JOIN app_screens s ON s.id = ms.screen_id
		WHERE m.code = 'principal'
		  AND s.code IN ('/', '/dashboards')
	`); err != nil {
		t.Fatalf("contar telas de Principal: %v", err)
	}
	if principalScreens != 2 {
		t.Fatalf("Principal deveria agrupar Início e Painéis, obteve %d", principalScreens)
	}

	var comprasScreens int
	if err := db.Get(&comprasScreens, `
		SELECT COUNT(*)
		FROM app_module_screens ms
		INNER JOIN app_modules m ON m.id = ms.module_id
		WHERE m.code = 'compras'
	`); err != nil {
		t.Fatalf("contar telas de Compras: %v", err)
	}
	if comprasScreens != 3 {
		t.Fatalf("Compras deveria agrupar 3 telas de requisição, obteve %d", comprasScreens)
	}

	var configScreens int
	if err := db.Get(&configScreens, `
		SELECT COUNT(*)
		FROM app_module_screens ms
		INNER JOIN app_modules m ON m.id = ms.module_id
		WHERE m.code = 'configuracoes'
	`); err != nil {
		t.Fatalf("contar telas de Configurações: %v", err)
	}
	if configScreens != 8 {
		t.Fatalf("Configurações deveria agrupar 8 telas, obteve %d", configScreens)
	}

	var dfeScreens int
	if err := db.Get(&dfeScreens, `
		SELECT COUNT(*)
		FROM app_module_screens ms
		INNER JOIN app_modules m ON m.id = ms.module_id
		WHERE m.code = 'monitor-dfe'
	`); err != nil {
		t.Fatalf("contar telas de Monitor DF-e: %v", err)
	}
	if dfeScreens != 3 {
		t.Fatalf("Monitor DF-e deveria agrupar Consulta DF-e, Empresas e Certificado, obteve %d", dfeScreens)
	}

	var moduleName, firstScreen string
	if err := db.QueryRow(`
		SELECT m.nome, s.code
		FROM app_modules m
		INNER JOIN app_module_screens ms ON ms.module_id = m.id
		INNER JOIN app_screens s ON s.id = ms.screen_id
		WHERE m.code = 'monitor-dfe'
		ORDER BY ms.sort_order
		LIMIT 1
	`).Scan(&moduleName, &firstScreen); err != nil {
		t.Fatalf("ler menu do Monitor DF-e: %v", err)
	}
	if moduleName != "Monitor DF-e" || firstScreen != "/monitor-dfe/consulta" {
		t.Fatalf("menu = %s / %s", moduleName, firstScreen)
	}

	var estoqueScreens int
	if err := db.Get(&estoqueScreens, `
		SELECT COUNT(*)
		FROM app_module_screens ms
		INNER JOIN app_modules m ON m.id = ms.module_id
		WHERE m.code = 'estoque'
	`); err != nil {
		t.Fatalf("contar telas de Estoque: %v", err)
	}
	if estoqueScreens != 1 {
		t.Fatalf("Estoque deveria ter a consulta multi-empresa, obteve %d", estoqueScreens)
	}
}

// Tabela legada usada apenas no teste de remoção.
const stagingPIReqParTableLegacy = `
CREATE TABLE STAGING_PIREQPAR (
	SUSR_ID TEXT NOT NULL,
	PIREQPAR_RECNUM INTEGER NOT NULL,
	PRIMARY KEY (SUSR_ID, PIREQPAR_RECNUM)
);
`
