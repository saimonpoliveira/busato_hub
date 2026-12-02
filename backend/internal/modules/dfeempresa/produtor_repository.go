package dfeempresa

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/busato/hub/backend/internal/dto"
)

func (r *Repository) CountProdutores(ctx context.Context, empresaID int) (int, error) {
	var count int
	if err := r.db.GetContext(ctx, &count, `SELECT COUNT(*) FROM z_dfe_produtor WHERE empresa_id = ?`, empresaID); err != nil {
		return 0, fmt.Errorf("contar produtores: %w", err)
	}
	return count, nil
}

func (r *Repository) ListProdutores(ctx context.Context, empresaID int) ([]dto.DfeProdutor, error) {
	var rows []produtorRow
	if err := r.db.SelectContext(ctx, &rows, `
		SELECT id, empresa_id, nome, documento, tipo_documento, inscricao_estadual, ativo
		FROM z_dfe_produtor
		WHERE empresa_id = ?
		ORDER BY nome, id
	`, empresaID); err != nil {
		return nil, fmt.Errorf("listar produtores: %w", err)
	}
	items := make([]dto.DfeProdutor, 0, len(rows))
	for _, row := range rows {
		items = append(items, row.toDTO())
	}
	return items, nil
}

func (r *Repository) GetProdutor(ctx context.Context, id int) (*dto.DfeProdutor, error) {
	var row produtorRow
	err := r.db.GetContext(ctx, &row, `
		SELECT id, empresa_id, nome, documento, tipo_documento, inscricao_estadual, ativo
		FROM z_dfe_produtor
		WHERE id = ?
	`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar produtor: %w", err)
	}
	item := row.toDTO()
	return &item, nil
}

func (r *Repository) ProdutorDocumentoExists(ctx context.Context, empresaID int, documento string, excludeID int) (bool, error) {
	var count int
	if err := r.db.GetContext(ctx, &count, `
		SELECT COUNT(*) FROM z_dfe_produtor
		WHERE empresa_id = ? AND documento = ? AND id <> ?
	`, empresaID, documento, excludeID); err != nil {
		return false, fmt.Errorf("verificar documento do produtor: %w", err)
	}
	return count > 0, nil
}

func (r *Repository) CreateProdutor(ctx context.Context, item dto.DfeProdutor) (*dto.DfeProdutor, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO z_dfe_produtor (empresa_id, nome, documento, tipo_documento, inscricao_estadual, ativo)
		VALUES (?, ?, ?, ?, ?, ?)
	`, item.EmpresaID, item.Nome, item.Documento, item.TipoDocumento, item.InscricaoEstadual, boolInt(item.Ativo))
	if err != nil {
		return nil, fmt.Errorf("criar produtor: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id do produtor: %w", err)
	}
	return r.GetProdutor(ctx, int(id))
}

func (r *Repository) UpdateProdutor(ctx context.Context, item dto.DfeProdutor) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE z_dfe_produtor
		SET nome = ?, documento = ?, tipo_documento = ?, inscricao_estadual = ?, ativo = ?
		WHERE id = ? AND empresa_id = ?
	`, item.Nome, item.Documento, item.TipoDocumento, item.InscricaoEstadual, boolInt(item.Ativo), item.ID, item.EmpresaID)
	if err != nil {
		return fmt.Errorf("atualizar produtor: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("confirmar atualização do produtor: %w", err)
	}
	if affected == 0 {
		return ErrProdutorNaoEncontrado
	}
	return nil
}

func (r *Repository) DeleteProdutor(ctx context.Context, id int) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar exclusão do produtor: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM z_dfe_produtor_certificado WHERE produtor_id = ?`, id); err != nil {
		return fmt.Errorf("excluir certificados do produtor: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM z_dfe_produtor WHERE id = ?`, id); err != nil {
		return fmt.Errorf("excluir produtor: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("confirmar exclusão do produtor: %w", err)
	}
	return nil
}

type produtorRow struct {
	ID                int    `db:"id"`
	EmpresaID         int    `db:"empresa_id"`
	Nome              string `db:"nome"`
	Documento         string `db:"documento"`
	TipoDocumento     string `db:"tipo_documento"`
	InscricaoEstadual string `db:"inscricao_estadual"`
	Ativo             int    `db:"ativo"`
}

func (row produtorRow) toDTO() dto.DfeProdutor {
	return dto.DfeProdutor{
		ID:                row.ID,
		EmpresaID:         row.EmpresaID,
		Nome:              row.Nome,
		Documento:         row.Documento,
		TipoDocumento:     row.TipoDocumento,
		InscricaoEstadual: row.InscricaoEstadual,
		Ativo:             row.Ativo == 1,
	}
}
