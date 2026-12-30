package estoqueconsulta

import (
	"context"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

func consultaAlmoxarifadosRelacionadosSQL(viewFrom string, params ListParams) (string, []any) {
	where, args := filtroConsulta(params)
	query := fmt.Sprintf(`
		SELECT
			RTRIM(ISNULL(v.AMX_CODIGO, '')) AS codigo,
			MAX(RTRIM(ISNULL(v.ALMOX_DESC, ''))) AS descricao
		FROM %s v%s`, viewFrom, where)
	if where == "" {
		query += `
		WHERE RTRIM(ISNULL(v.AMX_CODIGO, '')) <> ''`
	} else {
		query += `
		AND RTRIM(ISNULL(v.AMX_CODIGO, '')) <> ''`
	}
	query += `
		GROUP BY RTRIM(ISNULL(v.AMX_CODIGO, ''))
		ORDER BY RTRIM(ISNULL(v.AMX_CODIGO, ''))`
	return query, args
}

func listarAlmoxarifados(ctx context.Context, db *sqlx.DB, viewFrom, filtroAlmox string) ([]dto.EstoqueAlmox, error) {
	if db == nil {
		return nil, fmt.Errorf("conexão para ler almoxarifados indisponível")
	}

	query := fmt.Sprintf(`
		SELECT
			RTRIM(ISNULL(v.AMX_CODIGO, '')) AS codigo,
			MAX(RTRIM(ISNULL(v.ALMOX_DESC, ''))) AS descricao
		FROM %s v
		WHERE RTRIM(ISNULL(v.AMX_CODIGO, '')) <> ''`, viewFrom)
	if filtro := strings.TrimSpace(filtroAlmox); filtro != "" {
		query += " AND " + filtro
	}
	query += `
		GROUP BY RTRIM(ISNULL(v.AMX_CODIGO, ''))
		ORDER BY RTRIM(ISNULL(v.AMX_CODIGO, ''))`

	return lerAlmoxarifados(ctx, db, query, nil)
}

func listarAlmoxarifadosRelacionados(ctx context.Context, db *sqlx.DB, viewFrom string, params ListParams) ([]dto.EstoqueAlmox, error) {
	if db == nil {
		return nil, fmt.Errorf("conexão para ler almoxarifados indisponível")
	}
	query, args := consultaAlmoxarifadosRelacionadosSQL(viewFrom, params)
	return lerAlmoxarifados(ctx, db, query, args)
}

func lerAlmoxarifados(ctx context.Context, db *sqlx.DB, query string, args []any) ([]dto.EstoqueAlmox, error) {
	var rows []dto.EstoqueAlmox
	if err := db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, fmt.Errorf("listar almoxarifados: %w", err)
	}
	if rows == nil {
		rows = []dto.EstoqueAlmox{}
	}
	return rows, nil
}
