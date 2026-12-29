package dataview

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

const dataviewSelectFields = `
	id,
	name,
	COALESCE(description, '') AS description,
	type,
	datasource_id,
	script_id,
	COALESCE(endpoint, '') AS endpoint,
	COALESCE(http_method, '') AS http_method
`

const stepSelectFields = `
	id,
	dataview_id,
	step_order,
	name,
	step_type,
	datasource_id,
	script_id,
	COALESCE(input_name, '') AS input_name,
	COALESCE(right_input, '') AS right_input,
	COALESCE(output_name, '') AS output_name,
	COALESCE(table_name, '') AS table_name,
	COALESCE(incremental_column, '') AS incremental_column,
	lookback_days,
	COALESCE(join_kind, '') AS join_kind,
	COALESCE(match_mode, '') AS match_mode,
	COALESCE(union_mode, '') AS union_mode,
	COALESCE(load_mode, '') AS load_mode,
	enabled
`

const stepFieldSelectFields = `
	id,
	step_id,
	ordinal,
	COALESCE(source_field, '') AS source_field,
	COALESCE(target_field, '') AS target_field,
	COALESCE(data_type, '') AS data_type,
	COALESCE(expression, '') AS expression,
	is_key
`

const stepConditionSelectFields = `
	id,
	step_id,
	ordinal,
	field,
	operator,
	value_kind,
	COALESCE(value, '') AS value
`

type ListParams struct {
	Page     int
	PageSize int
	Search   string
}

type StepListParams struct {
	Page       int
	PageSize   int
	DataViewID int
}

// StepChildListParams serve às duas tabelas filhas da etapa.
type StepChildListParams struct {
	Page     int
	PageSize int
	StepID   int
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

func (r *Repository) List(ctx context.Context, params ListParams) ([]dto.DataView, int, error) {
	_, pageSize, offset := normalizePaging(params.Page, params.PageSize)

	where := ""
	var filterArgs []any
	if search := strings.TrimSpace(params.Search); search != "" {
		where = ` WHERE name LIKE ? OR description LIKE ? OR type LIKE ?`
		term := "%" + search + "%"
		filterArgs = append(filterArgs, term, term, term)
	}

	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM z_dataview`+where, filterArgs...); err != nil {
		return nil, 0, fmt.Errorf("contar z_dataview: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM z_dataview%s
		ORDER BY name
		LIMIT ? OFFSET ?
	`, dataviewSelectFields, where)

	args := append(append([]any{}, filterArgs...), pageSize, offset)

	items := []dto.DataView{}
	if err := r.db.SelectContext(ctx, &items, query, args...); err != nil {
		return nil, 0, fmt.Errorf("listar z_dataview: %w", err)
	}
	return items, total, nil
}

func (r *Repository) Get(ctx context.Context, id int) (*dto.DataView, error) {
	var item dto.DataView
	query := fmt.Sprintf(`SELECT %s FROM z_dataview WHERE id = ?`, dataviewSelectFields)
	if err := r.db.GetContext(ctx, &item, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar visão de dados: %w", err)
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, item dto.DataView) (*dto.DataView, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO z_dataview (name, description, type, datasource_id, script_id, endpoint, http_method)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, item.Name, item.Description, item.Type, item.DatasourceID, item.ScriptID, item.Endpoint, item.HTTPMethod)
	if err != nil {
		return nil, fmt.Errorf("inserir visão de dados: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id da visão de dados inserida: %w", err)
	}
	return r.Get(ctx, int(id))
}

func (r *Repository) Update(ctx context.Context, id int, item dto.DataView) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE z_dataview
		SET name = ?, description = ?, type = ?,
		    datasource_id = ?, script_id = ?, endpoint = ?, http_method = ?
		WHERE id = ?
	`, item.Name, item.Description, item.Type, item.DatasourceID, item.ScriptID, item.Endpoint, item.HTTPMethod, id)
	if err != nil {
		return false, fmt.Errorf("atualizar visão de dados: %w", err)
	}
	return rowsAffected(result, "atualização da visão de dados")
}

// Delete remove também as etapas, via ON DELETE CASCADE.
func (r *Repository) Delete(ctx context.Context, id int) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM z_dataview WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("excluir visão de dados: %w", err)
	}
	return rowsAffected(result, "exclusão da visão de dados")
}

func (r *Repository) DatasourceExists(ctx context.Context, id int) (bool, error) {
	return r.exists(ctx, `SELECT COUNT(*) FROM z_datasource WHERE id = ?`, id, "fonte de dados")
}

func (r *Repository) ScriptExists(ctx context.Context, id int) (bool, error) {
	return r.exists(ctx, `SELECT COUNT(*) FROM z_scripts WHERE id = ?`, id, "script")
}

func (r *Repository) exists(ctx context.Context, query string, id int, label string) (bool, error) {
	var count int
	if err := r.db.GetContext(ctx, &count, query, id); err != nil {
		return false, fmt.Errorf("verificar %s: %w", label, err)
	}
	return count > 0, nil
}

// ListStepsForExecution devolve todas as etapas ativas do pipeline, sem paginação.
func (r *Repository) ListStepsForExecution(ctx context.Context, dataviewID int) ([]dto.DataViewStep, error) {
	query := fmt.Sprintf(`
		SELECT %s
		FROM z_dataview_step
		WHERE dataview_id = ? AND enabled = 1
		ORDER BY step_order, id
	`, stepSelectFields)

	items := []dto.DataViewStep{}
	if err := r.db.SelectContext(ctx, &items, query, dataviewID); err != nil {
		return nil, fmt.Errorf("listar etapas do pipeline: %w", err)
	}
	return items, nil
}

// ListFieldsForStep devolve todas as colunas da etapa, na ordem.
func (r *Repository) ListFieldsForStep(ctx context.Context, stepID int) ([]dto.DataViewStepField, error) {
	query := fmt.Sprintf(`
		SELECT %s
		FROM z_dataview_step_field
		WHERE step_id = ?
		ORDER BY ordinal, id
	`, stepFieldSelectFields)

	items := []dto.DataViewStepField{}
	if err := r.db.SelectContext(ctx, &items, query, stepID); err != nil {
		return nil, fmt.Errorf("listar colunas da etapa: %w", err)
	}
	return items, nil
}

// ListConditionsForStep devolve todas as condições da etapa, na ordem.
func (r *Repository) ListConditionsForStep(ctx context.Context, stepID int) ([]dto.DataViewStepCondition, error) {
	query := fmt.Sprintf(`
		SELECT %s
		FROM z_dataview_step_condition
		WHERE step_id = ?
		ORDER BY ordinal, id
	`, stepConditionSelectFields)

	items := []dto.DataViewStepCondition{}
	if err := r.db.SelectContext(ctx, &items, query, stepID); err != nil {
		return nil, fmt.Errorf("listar condições da etapa: %w", err)
	}
	return items, nil
}

func (r *Repository) ListSteps(ctx context.Context, params StepListParams) ([]dto.DataViewStep, int, error) {
	_, pageSize, offset := normalizePaging(params.Page, params.PageSize)

	var total int
	if err := r.db.GetContext(ctx, &total, `
		SELECT COUNT(*) FROM z_dataview_step WHERE dataview_id = ?
	`, params.DataViewID); err != nil {
		return nil, 0, fmt.Errorf("contar z_dataview_step: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM z_dataview_step
		WHERE dataview_id = ?
		ORDER BY step_order, id
		LIMIT ? OFFSET ?
	`, stepSelectFields)

	items := []dto.DataViewStep{}
	if err := r.db.SelectContext(ctx, &items, query, params.DataViewID, pageSize, offset); err != nil {
		return nil, 0, fmt.Errorf("listar z_dataview_step: %w", err)
	}
	return items, total, nil
}

func (r *Repository) GetStep(ctx context.Context, id int) (*dto.DataViewStep, error) {
	var item dto.DataViewStep
	query := fmt.Sprintf(`SELECT %s FROM z_dataview_step WHERE id = ?`, stepSelectFields)
	if err := r.db.GetContext(ctx, &item, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar etapa: %w", err)
	}
	return &item, nil
}

// NextStepOrder devolve a posição livre no fim do pipeline.
func (r *Repository) NextStepOrder(ctx context.Context, dataviewID int) (int, error) {
	var last int
	if err := r.db.GetContext(ctx, &last, `
		SELECT COALESCE(MAX(step_order), 0) FROM z_dataview_step WHERE dataview_id = ?
	`, dataviewID); err != nil {
		return 0, fmt.Errorf("obter última posição das etapas: %w", err)
	}
	return last + 1, nil
}

func (r *Repository) CreateStep(ctx context.Context, item dto.DataViewStep) (*dto.DataViewStep, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO z_dataview_step (
			dataview_id, step_order, name, step_type, datasource_id, script_id,
			input_name, right_input, output_name, table_name, incremental_column, lookback_days,
			join_kind, match_mode, union_mode, load_mode, enabled
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, item.DataViewID, item.StepOrder, item.Name, item.StepType, item.DatasourceID, item.ScriptID,
		nullIfEmpty(item.InputName), nullIfEmpty(item.RightInput), nullIfEmpty(item.OutputName),
		nullIfEmpty(item.TableName), nullIfEmpty(item.IncrementalColumn), item.LookbackDays,
		nullIfEmpty(item.JoinKind), nullIfEmpty(item.MatchMode), nullIfEmpty(item.UnionMode),
		nullIfEmpty(item.LoadMode), boolToInt(item.Enabled))
	if err != nil {
		return nil, fmt.Errorf("inserir etapa: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id da etapa inserida: %w", err)
	}
	return r.GetStep(ctx, int(id))
}

func (r *Repository) UpdateStep(ctx context.Context, id int, item dto.DataViewStep) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE z_dataview_step
		SET step_order = ?, name = ?, step_type = ?, datasource_id = ?, script_id = ?,
		    input_name = ?, right_input = ?, output_name = ?, table_name = ?,
		    incremental_column = ?, lookback_days = ?, join_kind = ?, match_mode = ?,
		    union_mode = ?, load_mode = ?, enabled = ?
		WHERE id = ?
	`, item.StepOrder, item.Name, item.StepType, item.DatasourceID, item.ScriptID,
		nullIfEmpty(item.InputName), nullIfEmpty(item.RightInput), nullIfEmpty(item.OutputName),
		nullIfEmpty(item.TableName), nullIfEmpty(item.IncrementalColumn), item.LookbackDays,
		nullIfEmpty(item.JoinKind), nullIfEmpty(item.MatchMode), nullIfEmpty(item.UnionMode),
		nullIfEmpty(item.LoadMode), boolToInt(item.Enabled), id)
	if err != nil {
		return false, fmt.Errorf("atualizar etapa: %w", err)
	}
	return rowsAffected(result, "atualização da etapa")
}

func (r *Repository) DeleteStep(ctx context.Context, id int) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM z_dataview_step WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("excluir etapa: %w", err)
	}
	return rowsAffected(result, "exclusão da etapa")
}

func (r *Repository) ListFields(ctx context.Context, params StepChildListParams) ([]dto.DataViewStepField, int, error) {
	_, pageSize, offset := normalizePaging(params.Page, params.PageSize)

	var total int
	if err := r.db.GetContext(ctx, &total, `
		SELECT COUNT(*) FROM z_dataview_step_field WHERE step_id = ?
	`, params.StepID); err != nil {
		return nil, 0, fmt.Errorf("contar z_dataview_step_field: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM z_dataview_step_field
		WHERE step_id = ?
		ORDER BY ordinal, id
		LIMIT ? OFFSET ?
	`, stepFieldSelectFields)

	items := []dto.DataViewStepField{}
	if err := r.db.SelectContext(ctx, &items, query, params.StepID, pageSize, offset); err != nil {
		return nil, 0, fmt.Errorf("listar z_dataview_step_field: %w", err)
	}
	return items, total, nil
}

func (r *Repository) GetField(ctx context.Context, id int) (*dto.DataViewStepField, error) {
	var item dto.DataViewStepField
	query := fmt.Sprintf(`SELECT %s FROM z_dataview_step_field WHERE id = ?`, stepFieldSelectFields)
	if err := r.db.GetContext(ctx, &item, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar coluna da etapa: %w", err)
	}
	return &item, nil
}

func (r *Repository) NextFieldOrdinal(ctx context.Context, stepID int) (int, error) {
	return r.nextOrdinal(ctx, `
		SELECT COALESCE(MAX(ordinal), 0) FROM z_dataview_step_field WHERE step_id = ?
	`, stepID, "colunas da etapa")
}

func (r *Repository) CreateField(ctx context.Context, item dto.DataViewStepField) (*dto.DataViewStepField, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO z_dataview_step_field (step_id, ordinal, source_field, target_field, data_type, expression, is_key)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, item.StepID, item.Ordinal, nullIfEmpty(item.SourceField), nullIfEmpty(item.TargetField),
		nullIfEmpty(item.DataType), nullIfEmpty(item.Expression), boolToInt(item.IsKey))
	if err != nil {
		return nil, fmt.Errorf("inserir coluna da etapa: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id da coluna inserida: %w", err)
	}
	return r.GetField(ctx, int(id))
}

func (r *Repository) UpdateField(ctx context.Context, id int, item dto.DataViewStepField) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE z_dataview_step_field
		SET ordinal = ?, source_field = ?, target_field = ?, data_type = ?, expression = ?, is_key = ?
		WHERE id = ?
	`, item.Ordinal, nullIfEmpty(item.SourceField), nullIfEmpty(item.TargetField),
		nullIfEmpty(item.DataType), nullIfEmpty(item.Expression), boolToInt(item.IsKey), id)
	if err != nil {
		return false, fmt.Errorf("atualizar coluna da etapa: %w", err)
	}
	return rowsAffected(result, "atualização da coluna da etapa")
}

func (r *Repository) DeleteField(ctx context.Context, id int) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM z_dataview_step_field WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("excluir coluna da etapa: %w", err)
	}
	return rowsAffected(result, "exclusão da coluna da etapa")
}

func (r *Repository) ListConditions(
	ctx context.Context,
	params StepChildListParams,
) ([]dto.DataViewStepCondition, int, error) {
	_, pageSize, offset := normalizePaging(params.Page, params.PageSize)

	var total int
	if err := r.db.GetContext(ctx, &total, `
		SELECT COUNT(*) FROM z_dataview_step_condition WHERE step_id = ?
	`, params.StepID); err != nil {
		return nil, 0, fmt.Errorf("contar z_dataview_step_condition: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM z_dataview_step_condition
		WHERE step_id = ?
		ORDER BY ordinal, id
		LIMIT ? OFFSET ?
	`, stepConditionSelectFields)

	items := []dto.DataViewStepCondition{}
	if err := r.db.SelectContext(ctx, &items, query, params.StepID, pageSize, offset); err != nil {
		return nil, 0, fmt.Errorf("listar z_dataview_step_condition: %w", err)
	}
	return items, total, nil
}

func (r *Repository) GetCondition(ctx context.Context, id int) (*dto.DataViewStepCondition, error) {
	var item dto.DataViewStepCondition
	query := fmt.Sprintf(`SELECT %s FROM z_dataview_step_condition WHERE id = ?`, stepConditionSelectFields)
	if err := r.db.GetContext(ctx, &item, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar condição da etapa: %w", err)
	}
	return &item, nil
}

func (r *Repository) NextConditionOrdinal(ctx context.Context, stepID int) (int, error) {
	return r.nextOrdinal(ctx, `
		SELECT COALESCE(MAX(ordinal), 0) FROM z_dataview_step_condition WHERE step_id = ?
	`, stepID, "condições da etapa")
}

func (r *Repository) CreateCondition(
	ctx context.Context,
	item dto.DataViewStepCondition,
) (*dto.DataViewStepCondition, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO z_dataview_step_condition (step_id, ordinal, field, operator, value_kind, value)
		VALUES (?, ?, ?, ?, ?, ?)
	`, item.StepID, item.Ordinal, item.Field, item.Operator, item.ValueKind, nullIfEmpty(item.Value))
	if err != nil {
		return nil, fmt.Errorf("inserir condição da etapa: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id da condição inserida: %w", err)
	}
	return r.GetCondition(ctx, int(id))
}

func (r *Repository) UpdateCondition(ctx context.Context, id int, item dto.DataViewStepCondition) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE z_dataview_step_condition
		SET ordinal = ?, field = ?, operator = ?, value_kind = ?, value = ?
		WHERE id = ?
	`, item.Ordinal, item.Field, item.Operator, item.ValueKind, nullIfEmpty(item.Value), id)
	if err != nil {
		return false, fmt.Errorf("atualizar condição da etapa: %w", err)
	}
	return rowsAffected(result, "atualização da condição da etapa")
}

func (r *Repository) DeleteCondition(ctx context.Context, id int) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM z_dataview_step_condition WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("excluir condição da etapa: %w", err)
	}
	return rowsAffected(result, "exclusão da condição da etapa")
}

func (r *Repository) nextOrdinal(ctx context.Context, query string, stepID int, label string) (int, error) {
	var last int
	if err := r.db.GetContext(ctx, &last, query, stepID); err != nil {
		return 0, fmt.Errorf("obter última posição das %s: %w", label, err)
	}
	return last + 1, nil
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

func rowsAffected(result sql.Result, action string) (bool, error) {
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar %s: %w", action, err)
	}
	return affected > 0, nil
}
