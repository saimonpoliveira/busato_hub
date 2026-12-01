package dfeempresa

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

const (
	TipoCNPJ       = "cnpj"
	TipoCondominio = "condominio"
)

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

func (r *Repository) List(ctx context.Context, params ListParams) ([]dto.DfeEmpresa, int, error) {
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
		where = ` WHERE nome LIKE ? OR nome_fantasia LIKE ? OR IFNULL(cnpj, '') LIKE ?`
		term := "%" + search + "%"
		filterArgs = append(filterArgs, term, term, term)
	}

	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM z_dfe_empresa`+where, filterArgs...); err != nil {
		return nil, 0, fmt.Errorf("contar empresas: %w", err)
	}

	query := `
		SELECT id, tipo, nome, nome_fantasia, IFNULL(cnpj, '') AS cnpj, uf, inscricao_estadual, ativo
		FROM z_dfe_empresa` + where + `
		ORDER BY nome, id
		LIMIT ? OFFSET ?`
	args := append(append([]any{}, filterArgs...), pageSize, offset)

	var rows []empresaRow
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, 0, fmt.Errorf("listar empresas: %w", err)
	}
	items := make([]dto.DfeEmpresa, 0, len(rows))
	for _, row := range rows {
		items = append(items, row.toDTO())
	}
	return items, total, nil
}

func (r *Repository) Get(ctx context.Context, id int) (*dto.DfeEmpresa, error) {
	var row empresaRow
	err := r.db.GetContext(ctx, &row, `
		SELECT id, tipo, nome, nome_fantasia, IFNULL(cnpj, '') AS cnpj, uf, inscricao_estadual, ativo
		FROM z_dfe_empresa
		WHERE id = ?
	`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar empresa: %w", err)
	}
	item := row.toDTO()
	return &item, nil
}

type empresaRow struct {
	ID                int    `db:"id"`
	Tipo              string `db:"tipo"`
	Nome              string `db:"nome"`
	NomeFantasia      string `db:"nome_fantasia"`
	CNPJ              string `db:"cnpj"`
	UF                string `db:"uf"`
	InscricaoEstadual string `db:"inscricao_estadual"`
	Ativo             int    `db:"ativo"`
}

func (row empresaRow) toDTO() dto.DfeEmpresa {
	return dto.DfeEmpresa{
		ID:                row.ID,
		Tipo:              row.Tipo,
		Nome:              row.Nome,
		NomeFantasia:      row.NomeFantasia,
		CNPJ:              row.CNPJ,
		UF:                row.UF,
		InscricaoEstadual: row.InscricaoEstadual,
		Ativo:             row.Ativo == 1,
	}
}

func (r *Repository) CNPJExists(ctx context.Context, cnpj string, excludeID int) (bool, error) {
	if cnpj == "" {
		return false, nil
	}
	var count int
	if err := r.db.GetContext(ctx, &count, `
		SELECT COUNT(*) FROM z_dfe_empresa
		WHERE cnpj = ? AND id <> ?
	`, cnpj, excludeID); err != nil {
		return false, fmt.Errorf("verificar cnpj: %w", err)
	}
	return count > 0, nil
}

func (r *Repository) Create(ctx context.Context, item dto.DfeEmpresa) (*dto.DfeEmpresa, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO z_dfe_empresa (tipo, nome, nome_fantasia, cnpj, uf, inscricao_estadual, ativo)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, item.Tipo, item.Nome, item.NomeFantasia, nullIfEmpty(item.CNPJ), item.UF, item.InscricaoEstadual, boolInt(item.Ativo))
	if err != nil {
		return nil, fmt.Errorf("criar empresa: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id da empresa: %w", err)
	}
	return r.Get(ctx, int(id))
}

func (r *Repository) Update(ctx context.Context, item dto.DfeEmpresa) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE z_dfe_empresa
		SET nome = ?, nome_fantasia = ?, cnpj = ?, uf = ?, inscricao_estadual = ?, ativo = ?
		WHERE id = ?
	`, item.Nome, item.NomeFantasia, nullIfEmpty(item.CNPJ), item.UF, item.InscricaoEstadual, boolInt(item.Ativo), item.ID)
	if err != nil {
		return false, fmt.Errorf("atualizar empresa: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("confirmar atualização da empresa: %w", err)
	}
	return affected > 0, nil
}

func (r *Repository) Delete(ctx context.Context, id int) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM z_dfe_empresa WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("excluir empresa: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("confirmar exclusão da empresa: %w", err)
	}
	return affected > 0, nil
}

func nullIfEmpty(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
