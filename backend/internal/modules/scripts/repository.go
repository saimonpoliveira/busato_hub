package scripts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

const scriptSelectFields = `id, code, description, type, script_text`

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

func (r *Repository) List(ctx context.Context, params ListParams) ([]dto.Script, int, error) {
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize

	where := ""
	var filterArgs []any
	if search := strings.TrimSpace(params.Search); search != "" {
		where = ` WHERE code LIKE ? OR description LIKE ?`
		term := "%" + search + "%"
		filterArgs = append(filterArgs, term, term)
	}

	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM z_scripts`+where, filterArgs...); err != nil {
		return nil, 0, fmt.Errorf("contar z_scripts: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM z_scripts%s
		ORDER BY code
		LIMIT ? OFFSET ?
	`, scriptSelectFields, where)

	args := append(append([]any{}, filterArgs...), pageSize, offset)

	items := []dto.Script{}
	if err := r.db.SelectContext(ctx, &items, query, args...); err != nil {
		return nil, 0, fmt.Errorf("listar z_scripts: %w", err)
	}

	return items, total, nil
}

func (r *Repository) Get(ctx context.Context, id int) (*dto.Script, error) {
	var item dto.Script
	query := fmt.Sprintf(`SELECT %s FROM z_scripts WHERE id = ?`, scriptSelectFields)
	if err := r.db.GetContext(ctx, &item, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar script: %w", err)
	}
	return &item, nil
}

// CodeExists ignora o próprio registro em edições (excludeID > 0).
func (r *Repository) CodeExists(ctx context.Context, code string, excludeID int) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM z_scripts WHERE code = ? AND id <> ?`
	if err := r.db.GetContext(ctx, &count, query, code, excludeID); err != nil {
		return false, fmt.Errorf("verificar código duplicado: %w", err)
	}
	return count > 0, nil
}

func (r *Repository) Create(ctx context.Context, item dto.Script) (*dto.Script, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO z_scripts (code, description, type, script_text)
		VALUES (?, ?, ?, ?)
	`, item.Code, item.Description, item.Type, item.ScriptText)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrCodigoDuplicado
		}
		return nil, fmt.Errorf("inserir script: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id do script inserido: %w", err)
	}

	return r.Get(ctx, int(id))
}

func (r *Repository) Update(ctx context.Context, id int, item dto.Script) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE z_scripts
		SET code = ?, description = ?, type = ?, script_text = ?
		WHERE id = ?
	`, item.Code, item.Description, item.Type, item.ScriptText, id)
	if err != nil {
		if isUniqueViolation(err) {
			return false, ErrCodigoDuplicado
		}
		return false, fmt.Errorf("atualizar script: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar atualização do script: %w", err)
	}
	return affected > 0, nil
}

func (r *Repository) Delete(ctx context.Context, id int) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM z_scripts WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("excluir script: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar exclusão do script: %w", err)
	}
	return affected > 0, nil
}

// O driver SQLite não expõe código de erro tipado; a mensagem é o único discriminante.
func isUniqueViolation(err error) bool {
	return strings.Contains(err.Error(), "UNIQUE constraint failed")
}
