package estoqueconsulta

import (
	"strings"
	"testing"
)

func TestConsultaGruposRelacionadosUsaProdutosFiltrados(t *testing.T) {
	sql, _, err := consultaGruposRelacionadosSQL("dbo.VW_SALDO_PRODUTO_ALMOX_UNIFICADO", "PSGA", ListParams{
		Situacao:       "ativos",
		Almoxarifados:  []string{"104"},
		FiltroDatabase: "PSGA",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sql, "FROM [PSGA].dbo.SPRODUTO p") {
		t.Fatalf("deveria ler os grupos dos produtos filtrados: %s", sql)
	}
	if !strings.Contains(sql, "SELECT cprodutos FROM (") || !strings.Contains(sql, "GROUP BY RTRIM(ISNULL(CPRODUTOS, ''))") {
		t.Fatalf("deveria restringir aos produtos filtrados: %s", sql)
	}
	if !strings.Contains(sql, "RTRIM(v.AMX_CODIGO)") {
		t.Fatalf("deveria respeitar o filtro de almoxarifado: %s", sql)
	}
}

func TestConsultaGruposRelacionadosRespeitaSituacaoESaldo(t *testing.T) {
	sql, _, err := consultaGruposRelacionadosSQL("dbo.VW_SALDO_PRODUTO_ALMOX_UNIFICADO", "PSGA", ListParams{
		Situacao:       "ativos",
		Saldos:         []string{"pf"},
		Almoxarifados:  []string{"104"},
		FiltroDatabase: "PSGA",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sql, "ISNULL(INATIVO, 0) = 0") {
		t.Fatalf("deveria respeitar a situação: %s", sql)
	}
	if !strings.Contains(sql, "ISNULL(saldo_psga, 0) <> 0") {
		t.Fatalf("deveria respeitar o filtro de saldo: %s", sql)
	}
}

func TestConsultaAlmoxarifadosRelacionadosUsaProdutosFiltrados(t *testing.T) {
	sql, _ := consultaAlmoxarifadosRelacionadosSQL("dbo.VW_SALDO_PRODUTO_ALMOX_UNIFICADO", ListParams{
		Situacao:       "ativos",
		Search:         "parafuso",
		Grupos:         []string{"10"},
		Saldos:         []string{"pf"},
		FiltroDatabase: "PSGA",
	})
	if !strings.Contains(sql, "GROUP BY RTRIM(ISNULL(v.AMX_CODIGO, ''))") {
		t.Fatalf("deveria agrupar por almoxarifado: %s", sql)
	}
	if !strings.Contains(sql, "ISNULL(INATIVO, 0) = 0") {
		t.Fatalf("deveria respeitar a situação dos produtos: %s", sql)
	}
	if !strings.Contains(sql, "ISNULL(SALDO_PSGA, 0) <> 0") {
		t.Fatalf("deveria respeitar o saldo do próprio almoxarifado: %s", sql)
	}
	if strings.Contains(sql, "ISNULL(saldo_psga, 0) <> 0") {
		t.Fatalf("não deveria usar o saldo agregado do produto: %s", sql)
	}
	if !strings.Contains(sql, "RTRIM(p.CGRUPO)") {
		t.Fatalf("deveria respeitar o filtro de grupo: %s", sql)
	}
}

func TestConsultaProdutosAgrupaSaldosEValores(t *testing.T) {
	sql, _ := consultaProdutosSQL("dbo.VW_SALDO_PRODUTO_ALMOX_UNIFICADO", ListParams{Situacao: "todos"})
	if !strings.Contains(sql, "GROUP BY") {
		t.Fatalf("visão produtos deveria agrupar por produto: %s", sql)
	}
	if !strings.Contains(sql, "SUM(") {
		t.Fatalf("visão produtos deveria somar saldos e valores: %s", sql)
	}
	if strings.Contains(sql, "AS amx_codigo") || strings.Contains(sql, "AS almox_desc") {
		t.Fatalf("visão produtos não deve devolver almoxarifado: %s", sql)
	}
}

func TestConsultaSaldosIncluiSessaoEPrateleira(t *testing.T) {
	sql, _ := consultaSaldosSQL("[PSGA_BI].dbo.VW_SALDO_PRODUTO_ALMOX_UNIFICADO", "", nil, ListParams{Situacao: "todos"})
	if !strings.Contains(sql, "AS sessao") || !strings.Contains(sql, "AS prateleira") {
		t.Fatalf("consulta por almoxarifado deveria devolver sessão e prateleira: %s", sql)
	}
	if !strings.Contains(sql, "[PSGA_BI].dbo.FAT_SALDO_ATUAL") {
		t.Fatalf("sessão e prateleira deveriam vir de FAT_SALDO_ATUAL: %s", sql)
	}
}

func TestConsultaProdutosFiltraSaldoDepoisDeSomar(t *testing.T) {
	sql, _ := consultaProdutosSQL("dbo.VW_SALDO_PRODUTO_ALMOX_UNIFICADO", ListParams{
		Situacao: "todos",
		Saldos:   []string{"com_saldo"},
	})
	grupo := strings.Index(sql, "GROUP BY")
	saldo := strings.Index(sql, "ISNULL(saldo_total, 0) <> 0")
	if grupo < 0 || saldo < 0 || saldo < grupo {
		t.Fatalf("filtro de saldo da visão produtos deveria valer sobre o total agrupado: %s", sql)
	}
}

func TestVisaoConsultaPadraoMantemAlmoxarifados(t *testing.T) {
	if visaoConsulta("") != "almoxarifados" || visaoConsulta("produtos") != "produtos" {
		t.Fatalf("visão padrão deveria ser almoxarifados e produtos deveria ser aceita")
	}
}

func TestColunasExportacaoProdutosOmiteAlmoxarifado(t *testing.T) {
	colunas := colunasExportacaoVisao("", "produtos")
	temSaldo := false
	for _, coluna := range colunas {
		if coluna.chave == "almoxarifado" || coluna.chave == "amx_codigo" || coluna.chave == "almox_desc" || coluna.chave == "sessao" || coluna.chave == "prateleira" {
			t.Fatalf("exportação de produtos não deve incluir %s", coluna.chave)
		}
		if coluna.chave == "saldo_total" {
			temSaldo = true
		}
	}
	if len(colunas) < 3 || colunas[0].chave != "cprodutos" || colunas[1].chave != "descricao" || colunas[2].chave != "unidade" {
		t.Fatalf("exportação de produtos deveria começar por código, descrição e Un.: %+v", colunas)
	}
	if !temSaldo {
		t.Fatalf("exportação de produtos deveria incluir os saldos: %+v", colunas)
	}
}
