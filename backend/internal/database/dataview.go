package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

// migrateDataViewDropCode remove a coluna code de z_dataview. O índice único
// precisa sair antes: o SQLite recusa DROP COLUMN em coluna indexada.
func migrateDataViewDropCode(db *sqlx.DB) error {
	var hasColumn int
	if err := db.Get(&hasColumn, `
		SELECT COUNT(*) FROM pragma_table_info('z_dataview') WHERE name = 'code'
	`); err != nil {
		return fmt.Errorf("verificar coluna code em z_dataview: %w", err)
	}
	if hasColumn == 0 {
		return nil
	}

	if _, err := db.Exec(`DROP INDEX IF EXISTS z_dataview_code_key`); err != nil {
		return fmt.Errorf("remover índice z_dataview_code_key: %w", err)
	}
	if _, err := db.Exec(`ALTER TABLE z_dataview DROP COLUMN code`); err != nil {
		return fmt.Errorf("remover coluna code de z_dataview: %w", err)
	}

	return nil
}

// stepColumns são as colunas que substituíram o antigo config em JSON. Cada uma
// vale para um ou dois tipos de etapa.
var stepColumns = []struct {
	name string
	ddl  string
}{
	{"input_name", "TEXT"},
	{"right_input", "TEXT"},
	{"output_name", "TEXT"},
	{"table_name", "TEXT"},
	{"incremental_column", "TEXT"},
	{"lookback_days", "INTEGER"},
	{"join_kind", "TEXT"},
	{"match_mode", "TEXT"},
	{"union_mode", "TEXT"},
	{"load_mode", "TEXT"},
}

// migrateDataViewStepColumns troca o config em JSON por colunas específicas de
// cada tipo de etapa. O conteúdo do config não é convertido: as etapas gravadas
// antes desta versão precisam ser reconfiguradas na tela.
func migrateDataViewStepColumns(db *sqlx.DB) error {
	for _, column := range stepColumns {
		has, err := columnExists(db, "z_dataview_step", column.name)
		if err != nil {
			return err
		}
		if has {
			continue
		}
		if _, err := db.Exec(fmt.Sprintf(
			`ALTER TABLE z_dataview_step ADD COLUMN %s %s`, column.name, column.ddl,
		)); err != nil {
			return fmt.Errorf("adicionar coluna %s em z_dataview_step: %w", column.name, err)
		}
	}

	hasConfig, err := columnExists(db, "z_dataview_step", "config")
	if err != nil {
		return err
	}
	if hasConfig {
		if _, err := db.Exec(`ALTER TABLE z_dataview_step DROP COLUMN config`); err != nil {
			return fmt.Errorf("remover coluna config de z_dataview_step: %w", err)
		}
	}

	return nil
}

func columnExists(db *sqlx.DB, table, column string) (bool, error) {
	var count int
	if err := db.Get(&count, `
		SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?
	`, table, column); err != nil {
		return false, fmt.Errorf("verificar coluna %s em %s: %w", column, table, err)
	}
	return count > 0, nil
}
