package dfeempresa

import (
	"context"
	"fmt"

	"github.com/busato/hub/backend/internal/dto"
)

func (r *Repository) CertificateExists(ctx context.Context, id int) (bool, error) {
	var count int
	if err := r.db.GetContext(ctx, &count, `SELECT COUNT(*) FROM z_dfe_certificate WHERE id = ?`, id); err != nil {
		return false, fmt.Errorf("verificar certificado: %w", err)
	}
	return count > 0, nil
}

func (r *Repository) ListEmpresaVinculos(ctx context.Context, empresaID int) ([]dto.DfeVinculo, error) {
	return r.listVinculos(ctx, `
		SELECT v.certificado_id, v.tipo_dfe, v.ambiente, c.apelido
		FROM z_dfe_empresa_certificado v
		INNER JOIN z_dfe_certificate c ON c.id = v.certificado_id
		WHERE v.empresa_id = ?
		ORDER BY v.tipo_dfe, v.ambiente
	`, empresaID)
}

func (r *Repository) ListProdutorVinculos(ctx context.Context, produtorID int) ([]dto.DfeVinculo, error) {
	return r.listVinculos(ctx, `
		SELECT v.certificado_id, v.tipo_dfe, v.ambiente, c.apelido
		FROM z_dfe_produtor_certificado v
		INNER JOIN z_dfe_certificate c ON c.id = v.certificado_id
		WHERE v.produtor_id = ?
		ORDER BY v.tipo_dfe, v.ambiente
	`, produtorID)
}

func (r *Repository) listVinculos(ctx context.Context, query string, id int) ([]dto.DfeVinculo, error) {
	var items []dto.DfeVinculo
	if err := r.db.SelectContext(ctx, &items, query, id); err != nil {
		return nil, fmt.Errorf("listar certificados associados: %w", err)
	}
	if items == nil {
		items = []dto.DfeVinculo{}
	}
	return items, nil
}

func (r *Repository) ReplaceEmpresaVinculos(ctx context.Context, empresaID int, items []dto.DfeVinculo) error {
	return r.replaceVinculos(ctx, "z_dfe_empresa_certificado", "empresa_id", empresaID, items)
}

func (r *Repository) ReplaceProdutorVinculos(ctx context.Context, produtorID int, items []dto.DfeVinculo) error {
	return r.replaceVinculos(ctx, "z_dfe_produtor_certificado", "produtor_id", produtorID, items)
}

func (r *Repository) replaceVinculos(ctx context.Context, table, ownerColumn string, ownerID int, items []dto.DfeVinculo) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar associação de certificados: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE `+ownerColumn+` = ?`, ownerID); err != nil {
		return fmt.Errorf("limpar certificados associados: %w", err)
	}
	insert := `INSERT INTO ` + table + ` (` + ownerColumn + `, certificado_id, tipo_dfe, ambiente) VALUES (?, ?, ?, ?)`
	for _, item := range items {
		if _, err := tx.ExecContext(ctx, insert, ownerID, item.CertificadoID, item.TipoDFE, item.Ambiente); err != nil {
			return fmt.Errorf("associar certificado: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("confirmar associação de certificados: %w", err)
	}
	return nil
}
