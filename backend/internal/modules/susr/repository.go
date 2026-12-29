package susr

import (
	"context"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

const selectFields = `
	RTRIM(ID) AS ID,
	RTRIM(NAME) AS NAME
`

const activeUserFilter = `
	AND NOT EXISTS (
		SELECT 1
		FROM SINATIV
		WHERE SINATIV.IFILE = 300
		  AND RTRIM(SINATIV.SCHAVE) = RTRIM(SUSR.ID)
		  AND SINATIV.[STATUS] = 1
	)
`

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, page, pageSize int, term string) ([]dto.SusrUser, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize
	term = strings.TrimSpace(term)

	var total int
	var items []dto.SusrUser

	if term != "" {
		codePattern := term + "%"
		whereClause := `
			WHERE (
				RTRIM(SUSR.ID) LIKE @p1
				OR RTRIM(SUSR.NAME) LIKE '%' + @p2 + '%'
			)
		` + activeUserFilter
		if err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM SUSR "+whereClause, codePattern, term); err != nil {
			return nil, 0, fmt.Errorf("contar SUSR: %w", err)
		}
		query := fmt.Sprintf(`
			SELECT %s FROM SUSR
			%s
			ORDER BY RTRIM(ID)
			OFFSET @p3 ROWS FETCH NEXT @p4 ROWS ONLY
		`, selectFields, whereClause)
		if err := r.db.SelectContext(ctx, &items, query, codePattern, term, offset, pageSize); err != nil {
			return nil, 0, fmt.Errorf("listar SUSR: %w", err)
		}
	} else {
		whereClause := `WHERE 1 = 1` + activeUserFilter
		if err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM SUSR "+whereClause); err != nil {
			return nil, 0, fmt.Errorf("contar SUSR: %w", err)
		}
		query := fmt.Sprintf(`
			SELECT %s FROM SUSR
			%s
			ORDER BY RTRIM(ID)
			OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY
		`, selectFields, whereClause)
		if err := r.db.SelectContext(ctx, &items, query, offset, pageSize); err != nil {
			return nil, 0, fmt.Errorf("listar SUSR: %w", err)
		}
	}

	if items == nil {
		items = []dto.SusrUser{}
	}
	return items, total, nil
}
