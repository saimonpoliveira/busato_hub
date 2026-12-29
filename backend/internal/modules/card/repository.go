package card

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

const cardSelectFields = `
	id,
	name,
	COALESCE(description, '') AS description,
	type,
	dataview_id,
	COALESCE(chart_kind, '') AS chart_kind,
	COALESCE(chart_aggregation, '') AS chart_aggregation,
	COALESCE(category_field, '') AS category_field,
	COALESCE(value_field, '') AS value_field,
	COALESCE(value_fields, '') AS value_fields,
	enabled
`

type ListParams struct {
	Page     int
	PageSize int
	Search   string
}

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func normalizePaging(page, pageSize int) (int, int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	return page, pageSize, (page - 1) * pageSize
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]dto.Card, int, error) {
	_, pageSize, offset := normalizePaging(params.Page, params.PageSize)

	where := ""
	var filterArgs []any
	if search := strings.TrimSpace(params.Search); search != "" {
		where = ` WHERE name LIKE ? OR description LIKE ? OR type LIKE ?`
		term := "%" + search + "%"
		filterArgs = append(filterArgs, term, term, term)
	}

	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM z_card`+where, filterArgs...); err != nil {
		return nil, 0, fmt.Errorf("contar z_card: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s FROM z_card%s
		ORDER BY name
		LIMIT ? OFFSET ?
	`, cardSelectFields, where)

	args := append(append([]any{}, filterArgs...), pageSize, offset)
	items := []dto.Card{}
	if err := r.db.SelectContext(ctx, &items, query, args...); err != nil {
		return nil, 0, fmt.Errorf("listar z_card: %w", err)
	}
	return items, total, nil
}

func (r *Repository) Get(ctx context.Context, id int) (*dto.Card, error) {
	var item dto.Card
	query := fmt.Sprintf(`SELECT %s FROM z_card WHERE id = ?`, cardSelectFields)
	if err := r.db.GetContext(ctx, &item, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar card: %w", err)
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, item dto.Card) (*dto.Card, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO z_card (
			name, description, type, dataview_id,
			chart_kind, chart_aggregation, category_field, value_field, value_fields, enabled
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, item.Name, nullIfEmpty(item.Description), item.Type, item.DataViewID,
		nullIfEmpty(item.ChartKind), nullIfEmpty(item.ChartAggregation),
		nullIfEmpty(item.CategoryField), nullIfEmpty(item.ValueField),
		nullIfEmpty(item.ValueFieldsRaw), boolToInt(item.Enabled))
	if err != nil {
		return nil, fmt.Errorf("inserir card: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id do card: %w", err)
	}
	return r.Get(ctx, int(id))
}

func (r *Repository) Update(ctx context.Context, id int, item dto.Card) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE z_card
		SET name = ?, description = ?, type = ?, dataview_id = ?,
		    chart_kind = ?, chart_aggregation = ?, category_field = ?,
		    value_field = ?, value_fields = ?, enabled = ?
		WHERE id = ?
	`, item.Name, nullIfEmpty(item.Description), item.Type, item.DataViewID,
		nullIfEmpty(item.ChartKind), nullIfEmpty(item.ChartAggregation),
		nullIfEmpty(item.CategoryField), nullIfEmpty(item.ValueField),
		nullIfEmpty(item.ValueFieldsRaw), boolToInt(item.Enabled), id)
	if err != nil {
		return false, fmt.Errorf("atualizar card: %w", err)
	}
	return rowsAffected(result)
}

func (r *Repository) Delete(ctx context.Context, id int) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM z_card WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("excluir card: %w", err)
	}
	return rowsAffected(result)
}

func (r *Repository) DataViewExists(ctx context.Context, id int) (bool, error) {
	var count int
	if err := r.db.GetContext(ctx, &count, `SELECT COUNT(*) FROM z_dataview WHERE id = ?`, id); err != nil {
		return false, fmt.Errorf("verificar visão de dados: %w", err)
	}
	return count > 0, nil
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func rowsAffected(result sql.Result) (bool, error) {
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar linhas afetadas: %w", err)
	}
	return affected > 0, nil
}
