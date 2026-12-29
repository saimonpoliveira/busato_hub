package spessoas

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

const selectFields = `
	RTRIM(PES_CODIGO) AS SPESSOAS_COD,
	RTRIM(NOME_FANTASIA) AS NOME_FANTASIA
`

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) db(ctx context.Context) (*sqlx.DB, error) {
	return database.FromContext(ctx)
}

func (r *Repository) List(ctx context.Context, page, pageSize int, term string, comAdiantamento bool) ([]dto.SPessoas, int, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize

	term = strings.TrimSpace(term)
	whereClause := listWhereClause(term, comAdiantamento)

	var total int
	var items []dto.SPessoas

	if term != "" {
		codePattern := term + "%"
		countQuery := `SELECT COUNT(*) FROM SPESSOAS ` + whereClause
		if err := db.GetContext(ctx, &total, countQuery, codePattern, term); err != nil {
			return nil, 0, fmt.Errorf("contar SPESSOAS: %w", err)
		}
		query := fmt.Sprintf(`
			SELECT %s FROM SPESSOAS
			%s
			ORDER BY PES_CODIGO
			OFFSET @p3 ROWS FETCH NEXT @p4 ROWS ONLY
		`, selectFields, whereClause)
		if err := db.SelectContext(ctx, &items, query, codePattern, term, offset, pageSize); err != nil {
			return nil, 0, fmt.Errorf("listar SPESSOAS: %w", err)
		}
	} else {
		countQuery := `SELECT COUNT(*) FROM SPESSOAS ` + whereClause
		if err := db.GetContext(ctx, &total, countQuery); err != nil {
			return nil, 0, fmt.Errorf("contar SPESSOAS: %w", err)
		}
		query := fmt.Sprintf(
			"SELECT %s FROM SPESSOAS %s ORDER BY PES_CODIGO OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY",
			selectFields,
			whereClause,
		)
		if err := db.SelectContext(ctx, &items, query, offset, pageSize); err != nil {
			return nil, 0, fmt.Errorf("listar SPESSOAS: %w", err)
		}
	}

	if items == nil {
		items = []dto.SPessoas{}
	}
	return items, total, nil
}

func (r *Repository) Get(ctx context.Context, cod string, comAdiantamento bool) (*dto.SPessoas, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf("SELECT %s FROM SPESSOAS %s", selectFields, getWhereClause(comAdiantamento))
	var item dto.SPessoas
	if err := db.GetContext(ctx, &item, query, cod); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar SPESSOAS: %w", err)
	}
	return &item, nil
}
