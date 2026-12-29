package preferences

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type row struct {
	PrefKey   string `db:"pref_key"`
	PrefValue string `db:"pref_value"`
}

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListByUser(ctx context.Context, userID string) (map[string]string, error) {
	var rows []row
	query := `
		SELECT pref_key, pref_value
		FROM user_preferences
		WHERE user_id = ?
		ORDER BY pref_key
	`
	if err := r.db.SelectContext(ctx, &rows, query, userID); err != nil {
		return nil, fmt.Errorf("listar preferências: %w", err)
	}

	prefs := make(map[string]string, len(rows))
	for _, item := range rows {
		prefs[item.PrefKey] = item.PrefValue
	}
	return prefs, nil
}

func (r *Repository) UpsertMany(ctx context.Context, userID string, prefs map[string]string) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transação de preferências: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	query := `
		INSERT INTO user_preferences (user_id, pref_key, pref_value, updated_at)
		VALUES (?, ?, ?, datetime('now'))
		ON CONFLICT(user_id, pref_key) DO UPDATE SET
			pref_value = excluded.pref_value,
			updated_at = excluded.updated_at
	`

	for key, value := range prefs {
		if _, err := tx.ExecContext(ctx, query, userID, key, value); err != nil {
			return fmt.Errorf("salvar preferência %q: %w", key, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("confirmar preferências: %w", err)
	}
	return nil
}
