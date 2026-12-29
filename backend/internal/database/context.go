package database

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type userDBKey struct{}

// ContextWithDB associa a conexão SQL do usuário autenticado ao contexto da requisição.
func ContextWithDB(ctx context.Context, db *sqlx.DB) context.Context {
	return context.WithValue(ctx, userDBKey{}, db)
}

// FromContext retorna a conexão do usuário autenticado.
func FromContext(ctx context.Context) (*sqlx.DB, error) {
	db, ok := ctx.Value(userDBKey{}).(*sqlx.DB)
	if !ok || db == nil {
		return nil, fmt.Errorf("conexão do usuário não disponível")
	}
	return db, nil
}
