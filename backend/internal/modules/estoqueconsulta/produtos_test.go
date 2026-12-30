package estoqueconsulta

import (
	"strings"
	"testing"
)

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
		if coluna.chave == "almoxarifado" || coluna.chave == "amx_codigo" || coluna.chave == "almox_desc" {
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
