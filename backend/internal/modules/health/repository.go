package health

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db     *sqlx.DB
	driver string
}

func NewRepository(db *sqlx.DB, driver string) *Repository {
	return &Repository{db: db, driver: driver}
}

func (r *Repository) Ping(ctx context.Context) error {
	if err := r.db.PingContext(ctx); err != nil {
		return fmt.Errorf("ping banco: %w", err)
	}
	return nil
}

func (r *Repository) Driver() string {
	return r.driver
}
