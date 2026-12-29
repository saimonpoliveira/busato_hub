package dashboards

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/card"
	"github.com/jmoiron/sqlx"
)

const dashboardSelectFields = `
	id,
	name,
	COALESCE(description, '') AS description,
	enabled
`

const widgetSelectFields = `
	id,
	dashboard_id,
	card_id,
	COALESCE(title, '') AS title,
	ordinal,
	col,
	row,
	col_span,
	row_span,
	enabled
`

type ListParams struct {
	Page     int
	PageSize int
	Search   string
}

type WidgetListParams struct {
	Page        int
	PageSize    int
	DashboardID int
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

func (r *Repository) List(ctx context.Context, params ListParams) ([]dto.DashboardBoard, int, error) {
	_, pageSize, offset := normalizePaging(params.Page, params.PageSize)

	where := ""
	var filterArgs []any
	if search := strings.TrimSpace(params.Search); search != "" {
		where = ` WHERE name LIKE ? OR description LIKE ?`
		term := "%" + search + "%"
		filterArgs = append(filterArgs, term, term)
	}

	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM z_dashboard`+where, filterArgs...); err != nil {
		return nil, 0, fmt.Errorf("contar z_dashboard: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s FROM z_dashboard%s
		ORDER BY name
		LIMIT ? OFFSET ?
	`, dashboardSelectFields, where)

	args := append(append([]any{}, filterArgs...), pageSize, offset)
	items := []dto.DashboardBoard{}
	if err := r.db.SelectContext(ctx, &items, query, args...); err != nil {
		return nil, 0, fmt.Errorf("listar z_dashboard: %w", err)
	}
	return items, total, nil
}

func (r *Repository) Get(ctx context.Context, id int) (*dto.DashboardBoard, error) {
	var item dto.DashboardBoard
	query := fmt.Sprintf(`SELECT %s FROM z_dashboard WHERE id = ?`, dashboardSelectFields)
	if err := r.db.GetContext(ctx, &item, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar dashboard: %w", err)
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, item dto.DashboardBoard) (*dto.DashboardBoard, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO z_dashboard (name, description, enabled) VALUES (?, ?, ?)
	`, item.Name, nullIfEmpty(item.Description), boolToInt(item.Enabled))
	if err != nil {
		return nil, fmt.Errorf("inserir dashboard: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id do dashboard: %w", err)
	}
	return r.Get(ctx, int(id))
}

func (r *Repository) Update(ctx context.Context, id int, item dto.DashboardBoard) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE z_dashboard SET name = ?, description = ?, enabled = ? WHERE id = ?
	`, item.Name, nullIfEmpty(item.Description), boolToInt(item.Enabled), id)
	if err != nil {
		return false, fmt.Errorf("atualizar dashboard: %w", err)
	}
	return rowsAffected(result)
}

func (r *Repository) Delete(ctx context.Context, id int) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM z_dashboard WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("excluir dashboard: %w", err)
	}
	return rowsAffected(result)
}

// GetView devolve o painel ativo com widgets e cards ativos, já com o nome da
// visão de dados. Dashboards ou cards inativos não entram na exibição.
func (r *Repository) GetView(ctx context.Context, id int) (*dto.DashboardView, error) {
	var board dto.DashboardBoard
	query := fmt.Sprintf(`SELECT %s FROM z_dashboard WHERE id = ? AND enabled = 1`, dashboardSelectFields)
	if err := r.db.GetContext(ctx, &board, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar dashboard para exibição: %w", err)
	}

	widgets := []dto.DashboardWidgetView{}
	if err := r.db.SelectContext(ctx, &widgets, `
		SELECT
			w.id,
			COALESCE(NULLIF(TRIM(w.title), ''), c.name) AS title,
			w.ordinal,
			w.col,
			w.row,
			w.col_span,
			w.row_span,
			c.id AS card_id,
			c.name AS card_name,
			c.type AS card_type,
			COALESCE(c.description, '') AS card_description,
			COALESCE(c.chart_kind, '') AS chart_kind,
			COALESCE(c.chart_aggregation, '') AS chart_aggregation,
			COALESCE(c.category_field, '') AS category_field,
			COALESCE(c.value_field, '') AS value_field,
			COALESCE(c.value_fields, '') AS value_fields,
			c.dataview_id,
			COALESCE(d.name, '') AS dataview_name
		FROM z_widget w
		INNER JOIN z_card c ON c.id = w.card_id
		LEFT JOIN z_dataview d ON d.id = c.dataview_id
		WHERE w.dashboard_id = ? AND w.enabled = 1 AND c.enabled = 1
		ORDER BY w.ordinal, w.id
	`, id); err != nil {
		return nil, fmt.Errorf("listar widgets para exibição: %w", err)
	}
	for i := range widgets {
		widgets[i].ValueFields = card.DecodeValueFields(widgets[i].ValueFieldsRaw, widgets[i].ValueField)
	}

	return &dto.DashboardView{
		ID:          board.ID,
		Name:        board.Name,
		Description: board.Description,
		Widgets:     widgets,
	}, nil
}

func (r *Repository) ListWidgets(ctx context.Context, params WidgetListParams) ([]dto.Widget, int, error) {
	_, pageSize, offset := normalizePaging(params.Page, params.PageSize)

	var total int
	if err := r.db.GetContext(ctx, &total, `
		SELECT COUNT(*) FROM z_widget WHERE dashboard_id = ?
	`, params.DashboardID); err != nil {
		return nil, 0, fmt.Errorf("contar z_widget: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s FROM z_widget
		WHERE dashboard_id = ?
		ORDER BY ordinal, id
		LIMIT ? OFFSET ?
	`, widgetSelectFields)

	items := []dto.Widget{}
	if err := r.db.SelectContext(ctx, &items, query, params.DashboardID, pageSize, offset); err != nil {
		return nil, 0, fmt.Errorf("listar z_widget: %w", err)
	}
	return items, total, nil
}

func (r *Repository) GetWidget(ctx context.Context, id int) (*dto.Widget, error) {
	var item dto.Widget
	query := fmt.Sprintf(`SELECT %s FROM z_widget WHERE id = ?`, widgetSelectFields)
	if err := r.db.GetContext(ctx, &item, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar widget: %w", err)
	}
	return &item, nil
}

func (r *Repository) NextWidgetOrdinal(ctx context.Context, dashboardID int) (int, error) {
	var last int
	if err := r.db.GetContext(ctx, &last, `
		SELECT COALESCE(MAX(ordinal), 0) FROM z_widget WHERE dashboard_id = ?
	`, dashboardID); err != nil {
		return 0, fmt.Errorf("obter última posição dos widgets: %w", err)
	}
	return last + 1, nil
}

func (r *Repository) CreateWidget(ctx context.Context, item dto.Widget) (*dto.Widget, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO z_widget (
			dashboard_id, card_id, title, ordinal, col, row, col_span, row_span, enabled
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, item.DashboardID, item.CardID, nullIfEmpty(item.Title), item.Ordinal,
		item.Col, item.Row, item.ColSpan, item.RowSpan, boolToInt(item.Enabled))
	if err != nil {
		return nil, fmt.Errorf("inserir widget: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id do widget: %w", err)
	}
	return r.GetWidget(ctx, int(id))
}

func (r *Repository) UpdateWidget(ctx context.Context, id int, item dto.Widget) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE z_widget
		SET card_id = ?, title = ?, ordinal = ?, col = ?, row = ?, col_span = ?, row_span = ?, enabled = ?
		WHERE id = ?
	`, item.CardID, nullIfEmpty(item.Title), item.Ordinal, item.Col, item.Row,
		item.ColSpan, item.RowSpan, boolToInt(item.Enabled), id)
	if err != nil {
		return false, fmt.Errorf("atualizar widget: %w", err)
	}
	return rowsAffected(result)
}

func (r *Repository) DeleteWidget(ctx context.Context, id int) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM z_widget WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("excluir widget: %w", err)
	}
	return rowsAffected(result)
}

func (r *Repository) CardExists(ctx context.Context, id int) (bool, error) {
	var count int
	if err := r.db.GetContext(ctx, &count, `SELECT COUNT(*) FROM z_card WHERE id = ?`, id); err != nil {
		return false, fmt.Errorf("verificar card: %w", err)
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
