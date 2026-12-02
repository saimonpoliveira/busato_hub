package dfecertificate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

type ListParams struct {
	Page     int
	PageSize int
	Search   string
}

type storedCertificate struct {
	ID          int    `db:"id"`
	Apelido     string `db:"apelido"`
	FileName    string `db:"file_name"`
	FileContent string `db:"file_content"`
	Password    string `db:"password"`
}

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]dto.DfeCertificate, int, error) {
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
		where = ` WHERE apelido LIKE ? OR file_name LIKE ?`
		term := "%" + search + "%"
		filterArgs = append(filterArgs, term, term)
	}

	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM z_dfe_certificate`+where, filterArgs...); err != nil {
		return nil, 0, fmt.Errorf("contar certificados: %w", err)
	}

	query := `SELECT id, apelido, file_name FROM z_dfe_certificate` + where + ` ORDER BY apelido, id LIMIT ? OFFSET ?`
	args := append(append([]any{}, filterArgs...), pageSize, offset)

	items := []dto.DfeCertificate{}
	if err := r.db.SelectContext(ctx, &items, query, args...); err != nil {
		return nil, 0, fmt.Errorf("listar certificados: %w", err)
	}
	return items, total, nil
}

func (r *Repository) Get(ctx context.Context, id int) (*dto.DfeCertificate, error) {
	var item dto.DfeCertificate
	if err := r.db.GetContext(ctx, &item, `SELECT id, apelido, file_name FROM z_dfe_certificate WHERE id = ?`, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar certificado: %w", err)
	}
	return &item, nil
}

func (r *Repository) getStored(ctx context.Context, id int) (*storedCertificate, error) {
	var item storedCertificate
	if err := r.db.GetContext(ctx, &item, `
		SELECT id, apelido, file_name, file_content, password
		FROM z_dfe_certificate
		WHERE id = ?
	`, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar certificado: %w", err)
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, item storedCertificate) (*dto.DfeCertificate, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO z_dfe_certificate (apelido, file_name, file_content, password)
		VALUES (?, ?, ?, ?)
	`, item.Apelido, item.FileName, item.FileContent, item.Password)
	if err != nil {
		return nil, fmt.Errorf("criar certificado: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id do certificado: %w", err)
	}
	return r.Get(ctx, int(id))
}

func (r *Repository) Update(ctx context.Context, item storedCertificate) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE z_dfe_certificate
		SET apelido = ?, file_name = ?, file_content = ?, password = ?
		WHERE id = ?
	`, item.Apelido, item.FileName, item.FileContent, item.Password, item.ID)
	if err != nil {
		return false, fmt.Errorf("atualizar certificado: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("confirmar atualização do certificado: %w", err)
	}
	return affected > 0, nil
}

func (r *Repository) InUse(ctx context.Context, id int) (bool, error) {
	var count int
	if err := r.db.GetContext(ctx, &count, `
		SELECT
			(SELECT COUNT(*) FROM z_dfe_empresa_certificado WHERE certificado_id = ?) +
			(SELECT COUNT(*) FROM z_dfe_produtor_certificado WHERE certificado_id = ?)
	`, id, id); err != nil {
		return false, fmt.Errorf("verificar uso do certificado: %w", err)
	}
	return count > 0, nil
}

func (r *Repository) Delete(ctx context.Context, id int) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM z_dfe_certificate WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("excluir certificado: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("confirmar exclusão do certificado: %w", err)
	}
	return affected > 0, nil
}
