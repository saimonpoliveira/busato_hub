package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type User struct {
	ID  string `db:"ID"`
	PWD string `db:"PWD"`
}

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByID(ctx context.Context, id string) (*User, error) {
	query := `
		SELECT RTRIM(ID) AS ID, PWD
		FROM SUSR
		WHERE RTRIM(UPPER(ID)) = UPPER(RTRIM(@p1))
	`
	var user User
	if err := r.db.GetContext(ctx, &user, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar SUSR: %w", err)
	}
	return &user, nil
}
