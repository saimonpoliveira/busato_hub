package sproduto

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
	RTRIM(CPRODUTOS) AS SPRODUTO_COD,
	RTRIM(DESCRICAO) AS DESCRICAO
`

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) db(ctx context.Context) (*sqlx.DB, error) {
	return database.FromContext(ctx)
}

func (r *Repository) List(ctx context.Context, page, pageSize int, term string) ([]dto.SProduto, int, error) {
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

	var total int
	var items []dto.SProduto

	if term != "" {
		term = strings.TrimSpace(term)
		codePattern := term + "%"
		whereClause := `
			WHERE RTRIM(CPRODUTOS) LIKE @p1
				OR RTRIM(DESCRICAO) LIKE '%' + @p2 + '%'
		`
		countQuery := `SELECT COUNT(*) FROM SPRODUTO ` + whereClause
		if err := db.GetContext(ctx, &total, countQuery, codePattern, term); err != nil {
			return nil, 0, fmt.Errorf("contar SPRODUTO: %w", err)
		}
		query := fmt.Sprintf(`
			SELECT %s FROM SPRODUTO
			%s
			ORDER BY CPRODUTOS
			OFFSET @p3 ROWS FETCH NEXT @p4 ROWS ONLY
		`, selectFields, whereClause)
		if err := db.SelectContext(ctx, &items, query, codePattern, term, offset, pageSize); err != nil {
			return nil, 0, fmt.Errorf("listar SPRODUTO: %w", err)
		}
	} else {
		if err := db.GetContext(ctx, &total, "SELECT COUNT(*) FROM SPRODUTO"); err != nil {
			return nil, 0, fmt.Errorf("contar SPRODUTO: %w", err)
		}
		query := fmt.Sprintf(
			"SELECT %s FROM SPRODUTO ORDER BY CPRODUTOS OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY",
			selectFields,
		)
		if err := db.SelectContext(ctx, &items, query, offset, pageSize); err != nil {
			return nil, 0, fmt.Errorf("listar SPRODUTO: %w", err)
		}
	}

	if items == nil {
		items = []dto.SProduto{}
	}
	return items, total, nil
}

func (r *Repository) Get(ctx context.Context, cod string) (*dto.SProduto, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf("SELECT %s FROM SPRODUTO WHERE CPRODUTOS = @p1", selectFields)
	var item dto.SProduto
	if err := db.GetContext(ctx, &item, query, cod); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar SPRODUTO: %w", err)
	}
	return &item, nil
}
