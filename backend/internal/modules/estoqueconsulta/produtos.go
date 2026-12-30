package estoqueconsulta

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

func visaoConsulta(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), "produtos") {
		return "produtos"
	}
	return "almoxarifados"
}

func clausulasSaldo(params ListParams, total, pf, fho string) []string {
	clauses := make([]string, 0, 2)
	for _, saldo := range saldosConsulta(params) {
		switch saldo {
		case "com_saldo":
			clauses = append(clauses, "ISNULL("+total+", 0) <> 0")
		case "pf":
			clauses = append(clauses, "ISNULL("+pf+", 0) <> 0")
		case "fho":
			clauses = append(clauses, "ISNULL("+fho+", 0) <> 0")
		case "sem_saldo":
			clauses = append(clauses, "ISNULL("+total+", 0) = 0")
		case "sem_pf":
			clauses = append(clauses, "ISNULL("+pf+", 0) = 0")
		case "sem_fho":
			clauses = append(clauses, "ISNULL("+fho+", 0) = 0")
		}
	}
	return clauses
}

func filtroSaldosAgrupados(params ListParams) string {
	clauses := clausulasSaldo(params, "saldo_total", "saldo_psga", "saldo_fho")
	if len(clauses) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(clauses, " AND ")
}

func consultaProdutosSQL(viewFrom string, params ListParams) (string, []any) {
	where, args := filtroConsultaBase(params)
	inner := fmt.Sprintf(`
		SELECT
			RTRIM(ISNULL(CPRODUTOS, '')) AS cprodutos,
			MAX(RTRIM(ISNULL(DESCRICAO, ''))) AS descricao,
			MAX(RTRIM(ISNULL(UNIDADE, ''))) AS unidade,
			MAX(ISNULL(INATIVO, 0)) AS inativo,
			SUM(CAST(ISNULL(SALDO_PSGA, 0) AS float)) AS saldo_psga,
			SUM(CAST(ISNULL(SALDO_FHO, 0) AS float)) AS saldo_fho,
			SUM(CAST(ISNULL(SALDO_TOTAL, 0) AS float)) AS saldo_total,
			SUM(CAST(ISNULL(VALOR_PSGA, 0) AS float)) AS valor_psga,
			SUM(CAST(ISNULL(VALOR_FHO, 0) AS float)) AS valor_fho,
			SUM(CAST(ISNULL(VALOR_TOTAL, 0) AS float)) AS valor_total
		FROM %s v%s
		GROUP BY RTRIM(ISNULL(CPRODUTOS, ''))`, viewFrom, where)
	query := `
		SELECT
			cprodutos,
			descricao,
			unidade,
			inativo,
			CAST('' AS varchar(10)) AS sessao,
			CAST('' AS varchar(10)) AS prateleira,
			saldo_psga,
			saldo_fho,
			saldo_total,
			valor_psga,
			valor_fho,
			valor_total
		FROM (` + inner + `) p` + filtroSaldosAgrupados(params)
	return query, args
}

func listarProdutos(ctx context.Context, db *sqlx.DB, viewFrom string, params ListParams) ([]dto.EstoqueSaldo, int, error) {
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}

	base, args := consultaProdutosSQL(viewFrom, params)
	var total int
	if err := db.GetContext(ctx, &total, "SELECT COUNT(*) FROM ("+base+") q", args...); err != nil {
		return nil, 0, fmt.Errorf("contar produtos: %w", err)
	}

	ordem, ordemArgs := ordemConsultaProdutos(params)
	query := base + `
		ORDER BY ` + ordem + `
		OFFSET @offset ROWS FETCH NEXT @limite ROWS ONLY`
	args = append(args, ordemArgs...)
	args = append(args,
		sql.Named("offset", (page-1)*pageSize),
		sql.Named("limite", pageSize),
	)
	items, err := lerSaldos(ctx, db, query, args)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func listarTodosProdutos(ctx context.Context, db *sqlx.DB, viewFrom string, params ListParams) ([]dto.EstoqueSaldo, error) {
	query, args := consultaProdutosSQL(viewFrom, params)
	ordem, ordemArgs := ordemConsultaProdutos(params)
	query += `
		ORDER BY ` + ordem
	return lerSaldos(ctx, db, query, append(args, ordemArgs...))
}

func ordemConsultaProdutos(params ListParams) (string, []any) {
	ordem, args := ordemConsulta(params)
	return strings.Replace(ordem, ", AMX_CODIGO", "", 1), args
}
