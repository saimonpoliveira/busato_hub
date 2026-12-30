package estoqueconsulta

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

const viewName = "VW_SALDO_PRODUTO_ALMOX_UNIFICADO"

type ListParams struct {
	Page           int
	PageSize       int
	Search         string
	Situacao       string
	Saldo          string
	Saldos         []string
	Usuario        string
	FiltroAlmox    string
	FiltroDatabase string
	Grupos         []string
	Subgrupos      []string
	Almoxarifados  []string
	Visao          string
	Produto        string
	DetalhesAlmox  bool
}

type saldoRow struct {
	CProdutos  string          `db:"cprodutos"`
	Descricao  string          `db:"descricao"`
	Unidade    string          `db:"unidade"`
	Inativo    sql.NullInt64   `db:"inativo"`
	AmxCodigo  string          `db:"amx_codigo"`
	AlmoxDesc  string          `db:"almox_desc"`
	Sessao     string          `db:"sessao"`
	Prateleira string          `db:"prateleira"`
	SaldoPSGA  sql.NullFloat64 `db:"saldo_psga"`
	SaldoFHO   sql.NullFloat64 `db:"saldo_fho"`
	SaldoTotal sql.NullFloat64 `db:"saldo_total"`
	ValorPSGA  sql.NullFloat64 `db:"valor_psga"`
	ValorFHO   sql.NullFloat64 `db:"valor_fho"`
	ValorTotal sql.NullFloat64 `db:"valor_total"`
}

func (row saldoRow) toDTO() dto.EstoqueSaldo {
	item := dto.EstoqueSaldo{
		CProdutos:  strings.TrimSpace(row.CProdutos),
		Descricao:  strings.TrimSpace(row.Descricao),
		Unidade:    strings.TrimSpace(row.Unidade),
		Inativo:    row.Inativo.Valid && row.Inativo.Int64 != 0,
		AmxCodigo:  strings.TrimSpace(row.AmxCodigo),
		AlmoxDesc:  strings.TrimSpace(row.AlmoxDesc),
		Sessao:     strings.TrimSpace(row.Sessao),
		Prateleira: strings.TrimSpace(row.Prateleira),
	}
	if row.SaldoPSGA.Valid {
		v := row.SaldoPSGA.Float64
		item.SaldoPSGA = &v
	}
	if row.SaldoFHO.Valid {
		v := row.SaldoFHO.Float64
		item.SaldoFHO = &v
	}
	if row.SaldoTotal.Valid {
		v := row.SaldoTotal.Float64
		item.SaldoTotal = &v
	}
	if row.ValorPSGA.Valid {
		v := row.ValorPSGA.Float64
		item.ValorPSGA = &v
	}
	if row.ValorFHO.Valid {
		v := row.ValorFHO.Float64
		item.ValorFHO = &v
	}
	if row.ValorTotal.Valid {
		v := row.ValorTotal.Float64
		item.ValorTotal = &v
	}
	return item
}

func listar(ctx context.Context, db *sqlx.DB, viewFrom string, params ListParams) ([]dto.EstoqueSaldo, int, error) {
	if params.Visao == "produtos" {
		return listarProdutos(ctx, db, viewFrom, params)
	}
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}

	where, args := filtroConsulta(params)

	var total int
	countSQL := fmt.Sprintf(`SELECT COUNT(*) FROM %s v`, viewFrom) + where
	if err := db.GetContext(ctx, &total, countSQL, args...); err != nil {
		return nil, 0, fmt.Errorf("contar saldo unificado: %w", err)
	}

	query, args := consultaSaldosSQL(viewFrom, where, args, params)
	query += `
		OFFSET @offset ROWS FETCH NEXT @limite ROWS ONLY`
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

func listarTodos(ctx context.Context, db *sqlx.DB, viewFrom string, params ListParams) ([]dto.EstoqueSaldo, error) {
	if params.Visao == "produtos" {
		return listarTodosProdutos(ctx, db, viewFrom, params)
	}
	where, args := filtroConsulta(params)
	query, args := consultaSaldosSQL(viewFrom, where, args, params)
	return lerSaldos(ctx, db, query, args)
}

func tabelaBI(viewFrom, table string) string {
	viewFrom = strings.TrimSpace(viewFrom)
	if i := strings.LastIndex(strings.ToLower(viewFrom), ".dbo."); i >= 0 {
		return viewFrom[:i+5] + table
	}
	return "dbo." + table
}

func consultaSaldosSQL(viewFrom, where string, args []any, params ListParams) (string, []any) {
	query := fmt.Sprintf(`
		SELECT
			RTRIM(ISNULL(v.CPRODUTOS, '')) AS cprodutos,
			RTRIM(ISNULL(v.DESCRICAO, '')) AS descricao,
			RTRIM(ISNULL(v.UNIDADE, '')) AS unidade,
			v.INATIVO AS inativo,
			RTRIM(ISNULL(v.AMX_CODIGO, '')) AS amx_codigo,
			RTRIM(ISNULL(v.ALMOX_DESC, '')) AS almox_desc,
			RTRIM(ISNULL(loc.sessao, '')) AS sessao,
			RTRIM(ISNULL(loc.prateleira, '')) AS prateleira,
			CAST(v.SALDO_PSGA AS float) AS saldo_psga,
			CAST(v.SALDO_FHO AS float) AS saldo_fho,
			CAST(v.SALDO_TOTAL AS float) AS saldo_total,
			CAST(v.VALOR_PSGA AS float) AS valor_psga,
			CAST(v.VALOR_FHO AS float) AS valor_fho,
			CAST(v.VALOR_TOTAL AS float) AS valor_total
		FROM %s v
		LEFT JOIN (
			SELECT
				RTRIM(p.CPRODUTOS) AS loc_cprodutos,
				RTRIM(a.AMX_CODIGO) AS loc_amx_codigo,
				MAX(RTRIM(ISNULL(f.SESSAO, ''))) AS sessao,
				MAX(RTRIM(ISNULL(f.PRATELEIRA, ''))) AS prateleira
			FROM %s f
			INNER JOIN %s p ON p.SK_PRODUTO = f.SK_PRODUTO
			INNER JOIN %s a ON a.SK_ALMOX = f.SK_ALMOX
			GROUP BY RTRIM(p.CPRODUTOS), RTRIM(a.AMX_CODIGO)
		) loc ON loc.loc_cprodutos = RTRIM(ISNULL(v.CPRODUTOS, ''))
			AND loc.loc_amx_codigo = RTRIM(ISNULL(v.AMX_CODIGO, ''))`,
		viewFrom,
		tabelaBI(viewFrom, "FAT_SALDO_ATUAL"),
		tabelaBI(viewFrom, "DIM_PRODUTO"),
		tabelaBI(viewFrom, "DIM_ALMOXARIFADO"),
	) + where
	ordem, ordemArgs := ordemConsulta(params)
	query += `
		ORDER BY ` + ordem
	return query, append(args, ordemArgs...)
}

func lerSaldos(ctx context.Context, db *sqlx.DB, query string, args []any) ([]dto.EstoqueSaldo, error) {
	var rows []saldoRow
	if err := db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, fmt.Errorf("listar saldo unificado: %w", err)
	}
	items := make([]dto.EstoqueSaldo, 0, len(rows))
	for _, row := range rows {
		items = append(items, row.toDTO())
	}
	return items, nil
}

func filtroConsulta(params ListParams) (string, []any) {
	return filtroConsultaComSaldo(params, true)
}

func filtroConsultaBase(params ListParams) (string, []any) {
	return filtroConsultaComSaldo(params, false)
}

func filtroConsultaComSaldo(params ListParams, incluirSaldo bool) (string, []any) {
	clauses := make([]string, 0, 2)
	args := []any{}
	switch strings.ToLower(strings.TrimSpace(params.Situacao)) {
	case "inativos":
		clauses = append(clauses, "ISNULL(INATIVO, 0) <> 0")
	case "todos":
	default:
		clauses = append(clauses, "ISNULL(INATIVO, 0) = 0")
	}
	if incluirSaldo {
		clauses = append(clauses, clausulasSaldo(params, "SALDO_TOTAL", "SALDO_PSGA", "SALDO_FHO")...)
	}
	if produto := strings.TrimSpace(params.Produto); produto != "" {
		clauses = append(clauses, "RTRIM(CPRODUTOS) = @produto")
		args = append(args, sql.Named("produto", produto))
	}
	if buscaSQL, buscaArgs := filtroBusca(params.Search); buscaSQL != "" {
		clauses = append(clauses, buscaSQL)
		args = append(args, buscaArgs...)
	}
	if filtro := strings.TrimSpace(params.FiltroAlmox); filtro != "" {
		clauses = append(clauses, filtro)
	}
	if almoxSQL, almoxArgs := filtroAlmoxarifadosSelecionados(params.Almoxarifados); almoxSQL != "" {
		clauses = append(clauses, almoxSQL)
		args = append(args, almoxArgs...)
	}
	if grupoSQL, grupoArgs := filtroGrupoSubgrupo(params); grupoSQL != "" {
		clauses = append(clauses, grupoSQL)
		args = append(args, grupoArgs...)
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func saldosConsulta(params ListParams) []string {
	valores := params.Saldos
	if len(valores) == 0 && strings.TrimSpace(params.Saldo) != "" {
		valores = []string{params.Saldo}
	}
	vistos := make(map[string]struct{}, len(valores))
	saldos := make([]string, 0, len(valores))
	for _, valor := range valores {
		valor = strings.ToLower(strings.TrimSpace(valor))
		switch valor {
		case "com_saldo", "pf", "fho", "sem_saldo", "sem_pf", "sem_fho":
		default:
			continue
		}
		if _, ok := vistos[valor]; ok {
			continue
		}
		vistos[valor] = struct{}{}
		saldos = append(saldos, valor)
	}
	return saldos
}

func filtroBusca(search string) (string, []any) {
	tokens := tokensBusca(search)
	if len(tokens) == 0 {
		return "", nil
	}
	partes := make([]string, 0, len(tokens))
	args := make([]any, 0, len(tokens))
	for i, token := range tokens {
		nome := fmt.Sprintf("busca%d", i)
		partes = append(partes, fmt.Sprintf("(CPRODUTOS LIKE @%s OR DESCRICAO LIKE @%s)", nome, nome))
		args = append(args, sql.Named(nome, "%"+token+"%"))
	}
	return strings.Join(partes, " AND "), args
}

func ordemConsulta(params ListParams) (string, []any) {
	tokens := tokensBusca(params.Search)
	if len(tokens) == 0 {
		return "DESCRICAO, CPRODUTOS, AMX_CODIGO", nil
	}

	frase := strings.Join(tokens, " ")
	args := []any{
		sql.Named("ordemFrasePrefix", frase+"%"),
		sql.Named("ordemFrasePalavra", "% "+frase+"%"),
	}
	casos := []string{
		`WHEN LTRIM(RTRIM(ISNULL(CPRODUTOS, ''))) LIKE @ordemFrasePrefix
		   OR LTRIM(RTRIM(ISNULL(DESCRICAO, ''))) LIKE @ordemFrasePrefix THEN 0`,
		`WHEN LTRIM(RTRIM(ISNULL(CPRODUTOS, ''))) LIKE @ordemFrasePalavra
		   OR LTRIM(RTRIM(ISNULL(DESCRICAO, ''))) LIKE @ordemFrasePalavra THEN 1`,
	}
	if len(tokens) > 1 {
		args = append(args,
			sql.Named("ordemTermoPrefix", tokens[0]+"%"),
			sql.Named("ordemTermoPalavra", "% "+tokens[0]+"%"),
		)
		casos = append(casos,
			`WHEN LTRIM(RTRIM(ISNULL(CPRODUTOS, ''))) LIKE @ordemTermoPrefix
			   OR LTRIM(RTRIM(ISNULL(DESCRICAO, ''))) LIKE @ordemTermoPrefix THEN 2`,
			`WHEN LTRIM(RTRIM(ISNULL(CPRODUTOS, ''))) LIKE @ordemTermoPalavra
			   OR LTRIM(RTRIM(ISNULL(DESCRICAO, ''))) LIKE @ordemTermoPalavra THEN 3`,
		)
	}
	ordem := "CASE " + strings.Join(casos, " ") + " ELSE 4 END, DESCRICAO, CPRODUTOS, AMX_CODIGO"
	return ordem, args
}

func tokensBusca(search string) []string {
	busca := strings.TrimSpace(search)
	if busca == "" {
		return nil
	}
	if len(busca) > 80 {
		busca = busca[:80]
	}
	partes := strings.Fields(busca)
	tokens := make([]string, 0, len(partes))
	vistos := make(map[string]struct{}, len(partes))
	for _, parte := range partes {
		chave := strings.ToUpper(parte)
		if _, ok := vistos[chave]; ok {
			continue
		}
		vistos[chave] = struct{}{}
		tokens = append(tokens, parte)
		if len(tokens) == 8 {
			break
		}
	}
	return tokens
}

func filtroAlmoxarifadosSelecionados(codigos []string) (string, []any) {
	codigos = codigosSeguros(codigos)
	if len(codigos) == 0 {
		return "", nil
	}
	args := []any{}
	return clausulaIN("RTRIM(v.AMX_CODIGO)", "almox", codigos, &args), args
}

func filtroGrupoSubgrupo(params ListParams) (string, []any) {
	grupos := codigosSeguros(params.Grupos)
	subgrupos := codigosSeguros(params.Subgrupos)
	if len(grupos) == 0 && len(subgrupos) == 0 {
		return "", nil
	}
	base, err := nomeBaseSQL(params.FiltroDatabase)
	if err != nil {
		return "", nil
	}

	condicoes := []string{"RTRIM(p.CPRODUTOS) = RTRIM(v.CPRODUTOS)"}
	args := []any{}
	if len(grupos) > 0 {
		condicoes = append(condicoes, clausulaIN("RTRIM(p.CGRUPO)", "grupo", grupos, &args))
	}
	if len(subgrupos) > 0 {
		condicoes = append(condicoes, clausulaIN("RTRIM(p.SGR_COD)", "subgrupo", subgrupos, &args))
	}
	sqlGrupo := fmt.Sprintf(`EXISTS (
		SELECT 1
		FROM [%s].dbo.SPRODUTO p
		WHERE %s
	)`, base, strings.Join(condicoes, " AND "))
	return sqlGrupo, args
}

func clausulaIN(campo, prefixo string, valores []string, args *[]any) string {
	placeholders := make([]string, 0, len(valores))
	for i, valor := range valores {
		nome := fmt.Sprintf("%s%d", prefixo, i)
		placeholders = append(placeholders, "@"+nome)
		*args = append(*args, sql.Named(nome, valor))
	}
	return campo + " IN (" + strings.Join(placeholders, ", ") + ")"
}

func codigosSeguros(valores []string) []string {
	seguros := make([]string, 0, len(valores))
	vistos := make(map[string]struct{}, len(valores))
	for _, valor := range valores {
		valor = strings.TrimSpace(valor)
		if !codigoGrupoSeguro(valor) {
			continue
		}
		if _, ok := vistos[valor]; ok {
			continue
		}
		vistos[valor] = struct{}{}
		seguros = append(seguros, valor)
	}
	return seguros
}

func codigoProdutoSeguro(valor string) bool {
	if valor == "" || len(valor) > 40 {
		return false
	}
	for _, r := range valor {
		if r < 32 {
			return false
		}
	}
	return true
}

func codigoGrupoSeguro(valor string) bool {
	if valor == "" || len(valor) > 20 {
		return false
	}
	for _, r := range valor {
		if (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '.' && r != '_' && r != '-' {
			return false
		}
	}
	return true
}

func viewAusente(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, strings.ToLower(viewName)) && !strings.Contains(msg, "saldo unificado") {
		return false
	}
	return strings.Contains(msg, "invalid object") ||
		strings.Contains(msg, "inválido") ||
		strings.Contains(msg, "invalido")
}

func acessoNegado(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "permission was denied"),
		strings.Contains(msg, "permission denied"),
		strings.Contains(msg, "login failed"),
		strings.Contains(msg, "cannot open database"),
		strings.Contains(msg, "not able to access the database"),
		strings.Contains(msg, "current security context"),
		strings.Contains(msg, "não é possível abrir o banco"),
		strings.Contains(msg, "nao e possivel abrir o banco"),
		strings.Contains(msg, "não pode acessar o banco"),
		strings.Contains(msg, "nao pode acessar o banco"),
		strings.Contains(msg, "contexto de segurança"),
		strings.Contains(msg, "contexto de seguranca"):
		return true
	default:
		return false
	}
}
