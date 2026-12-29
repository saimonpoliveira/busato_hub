package access

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/busato/hub/backend/internal/dto"

	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {

	return &Repository{db: db}

}

func (r *Repository) ListScreens(ctx context.Context) ([]dto.AppScreen, error) {

	var screens []dto.AppScreen

	query := `

		SELECT id, code, modulo, nome

		FROM app_screens

		ORDER BY id

	`

	if err := r.db.SelectContext(ctx, &screens, query); err != nil {

		return nil, fmt.Errorf("listar telas: %w", err)

	}

	if screens == nil {

		screens = []dto.AppScreen{}

	}

	return screens, nil

}

type userScreenAccessRow struct {
	ID int `db:"id"`

	Code string `db:"code"`
}

func (r *Repository) ListUserScreenAccess(ctx context.Context, userID string) ([]int, []string, error) {

	var rows []userScreenAccessRow

	query := `

		SELECT s.id, s.code

		FROM user_screen_access usa

		INNER JOIN app_screens s ON s.id = usa.screen_id

		WHERE UPPER(TRIM(usa.user_id)) = UPPER(TRIM(?))

		ORDER BY s.id

	`

	if err := r.db.SelectContext(ctx, &rows, query, userID); err != nil {

		return nil, nil, fmt.Errorf("listar permissões do usuário: %w", err)

	}

	screenIDs := make([]int, 0, len(rows))

	screenCodes := make([]string, 0, len(rows))

	for _, row := range rows {

		screenIDs = append(screenIDs, row.ID)

		screenCodes = append(screenCodes, row.Code)

	}

	return screenIDs, screenCodes, nil

}

func (r *Repository) ReplaceUserScreenIDs(ctx context.Context, userID string, screenIDs []int) error {

	tx, err := r.db.BeginTxx(ctx, nil)

	if err != nil {

		return fmt.Errorf("iniciar transação de permissões: %w", err)

	}

	defer tx.Rollback() //nolint:errcheck

	if _, err := tx.ExecContext(ctx, `

		DELETE FROM user_screen_access

		WHERE UPPER(TRIM(user_id)) = UPPER(TRIM(?))

	`, userID); err != nil {

		return fmt.Errorf("limpar permissões do usuário: %w", err)

	}

	insertQuery := `

		INSERT INTO user_screen_access (user_id, screen_id, updated_at)

		VALUES (?, ?, datetime('now'))

	`

	for _, screenID := range screenIDs {

		if _, err := tx.ExecContext(ctx, insertQuery, userID, screenID); err != nil {

			return fmt.Errorf("salvar permissão %d: %w", screenID, err)

		}

	}

	if err := tx.Commit(); err != nil {

		return fmt.Errorf("confirmar permissões: %w", err)

	}

	return nil

}

func (r *Repository) ScreenExists(ctx context.Context, screenID int) (bool, error) {

	var count int

	if err := r.db.GetContext(ctx, &count, `SELECT COUNT(*) FROM app_screens WHERE id = ?`, screenID); err != nil {

		return false, fmt.Errorf("verificar tela: %w", err)

	}

	return count > 0, nil

}

func (r *Repository) UserAccessConfigured(ctx context.Context, userID string) (bool, error) {
	var configured int
	err := r.db.GetContext(ctx, &configured, `
		SELECT configured
		FROM user_screen_policy
		WHERE UPPER(TRIM(user_id)) = UPPER(TRIM(?))
	`, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("ler política de telas: %w", err)
	}
	return configured != 0, nil
}

func (r *Repository) MarkUserAccessConfigured(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_screen_policy (user_id, configured, updated_at)
		VALUES (?, 1, datetime('now'))
		ON CONFLICT(user_id) DO UPDATE SET
			configured = 1,
			updated_at = datetime('now')
	`, userID)
	if err != nil {
		return fmt.Errorf("marcar permissões configuradas: %w", err)
	}
	return nil
}
