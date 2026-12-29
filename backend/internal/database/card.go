package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

// migrateCardChartColumns adiciona a configuração de gráfico ao card CHART.
func migrateCardChartColumns(db *sqlx.DB) error {
	columns := []struct {
		name string
		ddl  string
	}{
		{"chart_kind", "TEXT"},
		{"chart_aggregation", "TEXT"},
		{"category_field", "TEXT"},
		{"value_field", "TEXT"},
		{"value_fields", "TEXT"},
	}
	for _, column := range columns {
		has, err := columnExists(db, "z_card", column.name)
		if err != nil {
			return err
		}
		if has {
			continue
		}
		if _, err := db.Exec(fmt.Sprintf(
			`ALTER TABLE z_card ADD COLUMN %s %s`, column.name, column.ddl,
		)); err != nil {
			return fmt.Errorf("adicionar coluna %s em z_card: %w", column.name, err)
		}
	}
	return nil
}
