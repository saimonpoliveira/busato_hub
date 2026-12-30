package estoqueconsulta

import (
	"context"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

type grupoProduto struct {
	CProdutos string `db:"cprodutos"`
	GrupoCod  string `db:"grupo_cod"`
	Grupo     string `db:"grupo"`
	SubCod    string `db:"sub_cod"`
	Subgrupo  string `db:"subgrupo"`
}

func completarGrupos(ctx context.Context, db *sqlx.DB, databaseName string, items []dto.EstoqueSaldo) error {
	if len(items) == 0 {
		return nil
	}
	base, err := nomeBaseSQL(databaseName)
	if err != nil {
		return err
	}
	if db == nil {
		return fmt.Errorf("conexão para ler grupo do produto indisponível")
	}

	codigos := make([]string, 0, len(items))
	vistos := make(map[string]struct{}, len(items))
	for _, item := range items {
		codigo := strings.TrimSpace(item.CProdutos)
		if codigo == "" {
			continue
		}
		if _, ok := vistos[codigo]; ok {
			continue
		}
		vistos[codigo] = struct{}{}
		codigos = append(codigos, codigo)
	}
	if len(codigos) == 0 {
		return nil
	}

	porProduto := make(map[string]grupoProduto, len(codigos))
	for _, lote := range lotesCodigos(codigos, 500) {
		query, args, err := sqlx.In(fmt.Sprintf(`
		SELECT
			RTRIM(p.CPRODUTOS) AS cprodutos,
			RTRIM(ISNULL(p.CGRUPO, '')) AS grupo_cod,
			RTRIM(ISNULL(g.DESCRICAO, '')) AS grupo,
			RTRIM(ISNULL(p.SGR_COD, '')) AS sub_cod,
			RTRIM(ISNULL(s.DESCRICAO, '')) AS subgrupo
		FROM [%s].dbo.SPRODUTO p
		LEFT JOIN [%s].dbo.SGRUPO g
			ON RTRIM(g.CODIGO) = RTRIM(p.CGRUPO)
		LEFT JOIN [%s].dbo.SSUBGRP s
			ON RTRIM(s.GRP_COD) = RTRIM(p.CGRUPO)
		 AND RTRIM(s.SGR_COD) = RTRIM(p.SGR_COD)
		WHERE RTRIM(p.CPRODUTOS) IN (?)`, base, base, base), lote)
		if err != nil {
			return fmt.Errorf("montar consulta de grupo: %w", err)
		}

		var rows []grupoProduto
		if err := db.SelectContext(ctx, &rows, db.Rebind(query), args...); err != nil {
			return fmt.Errorf("ler grupo do produto: %w", err)
		}
		for _, row := range rows {
			porProduto[strings.TrimSpace(row.CProdutos)] = row
		}
	}
	for i := range items {
		row, ok := porProduto[strings.TrimSpace(items[i].CProdutos)]
		if !ok {
			continue
		}
		items[i].GrupoCodigo = strings.TrimSpace(row.GrupoCod)
		items[i].GrupoDescricao = strings.TrimSpace(row.Grupo)
		items[i].SubgrupoCodigo = strings.TrimSpace(row.SubCod)
		items[i].SubgrupoDescricao = strings.TrimSpace(row.Subgrupo)
		items[i].Grupo = rotuloGrupo(row.GrupoCod, row.Grupo)
		items[i].Subgrupo = rotuloGrupo(row.SubCod, row.Subgrupo)
	}
	return nil
}

func lotesCodigos(codigos []string, tamanho int) [][]string {
	if tamanho < 1 {
		tamanho = 1
	}
	lotes := make([][]string, 0, (len(codigos)+tamanho-1)/tamanho)
	for inicio := 0; inicio < len(codigos); inicio += tamanho {
		fim := inicio + tamanho
		if fim > len(codigos) {
			fim = len(codigos)
		}
		lotes = append(lotes, codigos[inicio:fim])
	}
	return lotes
}

func listarGrupos(ctx context.Context, db *sqlx.DB, databaseName string) ([]dto.EstoqueGrupo, error) {
	base, err := nomeBaseSQL(databaseName)
	if err != nil {
		return nil, err
	}
	if db == nil {
		return nil, fmt.Errorf("conexão para ler grupos indisponível")
	}
	var rows []dto.EstoqueGrupo
	query := fmt.Sprintf(`
		SELECT RTRIM(CODIGO) AS codigo, RTRIM(ISNULL(DESCRICAO, '')) AS descricao
		FROM [%s].dbo.SGRUPO
		ORDER BY RTRIM(CODIGO)`, base)
	if err := db.SelectContext(ctx, &rows, query); err != nil {
		return nil, fmt.Errorf("listar grupos: %w", err)
	}
	if rows == nil {
		rows = []dto.EstoqueGrupo{}
	}
	return rows, nil
}

func consultaGruposRelacionadosSQL(viewFrom, databaseName string, params ListParams) (string, []any, error) {
	base, err := nomeBaseSQL(databaseName)
	if err != nil {
		return "", nil, err
	}
	produtosSQL, args := consultaProdutosSQL(viewFrom, params)
	query := fmt.Sprintf(`
		SELECT DISTINCT
			RTRIM(p.CGRUPO) AS codigo,
			RTRIM(ISNULL(g.DESCRICAO, '')) AS descricao
		FROM [%s].dbo.SPRODUTO p
		LEFT JOIN [%s].dbo.SGRUPO g
			ON RTRIM(g.CODIGO) = RTRIM(p.CGRUPO)
		WHERE RTRIM(p.CPRODUTOS) IN (
			SELECT cprodutos FROM (`+produtosSQL+`) produtos_filtrados
		)
		  AND RTRIM(ISNULL(p.CGRUPO, '')) <> ''
		ORDER BY codigo`, base, base)
	return query, args, nil
}

func listarGruposRelacionados(ctx context.Context, db *sqlx.DB, viewFrom, databaseName string, params ListParams) ([]dto.EstoqueGrupo, error) {
	if db == nil {
		return nil, fmt.Errorf("conexão para ler grupos indisponível")
	}
	query, args, err := consultaGruposRelacionadosSQL(viewFrom, databaseName, params)
	if err != nil {
		return nil, err
	}
	var rows []dto.EstoqueGrupo
	if err := db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, fmt.Errorf("listar grupos filtrados: %w", err)
	}
	if rows == nil {
		rows = []dto.EstoqueGrupo{}
	}
	return rows, nil
}

func listarSubgrupos(ctx context.Context, db *sqlx.DB, databaseName string, grupos []string) ([]dto.EstoqueSubgrupo, error) {
	base, err := nomeBaseSQL(databaseName)
	if err != nil {
		return nil, err
	}
	if db == nil {
		return nil, fmt.Errorf("conexão para ler subgrupos indisponível")
	}

	query := fmt.Sprintf(`
		SELECT
			RTRIM(GRP_COD) AS grupo,
			RTRIM(SGR_COD) AS codigo,
			RTRIM(ISNULL(DESCRICAO, '')) AS descricao
		FROM [%s].dbo.SSUBGRP`, base)
	args := []any{}
	grupos = codigosSeguros(grupos)
	if len(grupos) > 0 {
		query += " WHERE " + clausulaIN("RTRIM(GRP_COD)", "grupo", grupos, &args)
	}
	query += " ORDER BY RTRIM(SGR_COD)"

	var rows []dto.EstoqueSubgrupo
	if err := db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, fmt.Errorf("listar subgrupos: %w", err)
	}
	if rows == nil {
		rows = []dto.EstoqueSubgrupo{}
	}
	return rows, nil
}

func rotuloGrupo(codigo, descricao string) string {
	codigo = strings.TrimSpace(codigo)
	descricao = strings.TrimSpace(descricao)
	switch {
	case codigo != "" && descricao != "":
		return codigo + " " + descricao
	case descricao != "":
		return descricao
	default:
		return codigo
	}
}
