package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

// migrateScriptsType acrescenta a coluna type em z_scripts. Os scripts que já
// existem são todos SQL, que é o default da coluna.
func migrateScriptsType(db *sqlx.DB) error {
	var hasColumn int
	if err := db.Get(&hasColumn, `
		SELECT COUNT(*) FROM pragma_table_info('z_scripts') WHERE name = 'type'
	`); err != nil {
		return fmt.Errorf("verificar coluna type em z_scripts: %w", err)
	}
	if hasColumn > 0 {
		return nil
	}

	if _, err := db.Exec(`
		ALTER TABLE z_scripts ADD COLUMN type TEXT NOT NULL DEFAULT 'SQL'
	`); err != nil {
		return fmt.Errorf("acrescentar coluna type em z_scripts: %w", err)
	}

	return nil
}
