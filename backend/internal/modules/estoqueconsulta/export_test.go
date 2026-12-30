package estoqueconsulta

import (
	"bytes"
	"testing"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/xuri/excelize/v2"
)

func TestExportacaoProdutosExigeUmAlmoxarifado(t *testing.T) {
	if err := validarExportacaoProdutos("produtos", nil); err == nil {
		t.Fatal("visão produtos sem almoxarifado deveria recusar a exportação")
	}
	if err := validarExportacaoProdutos("produtos", []string{"101", "102"}); err == nil {
		t.Fatal("visão produtos com mais de um almoxarifado deveria recusar a exportação")
	}
	if err := validarExportacaoProdutos("produtos", []string{"101"}); err != nil {
		t.Fatalf("visão produtos com um almoxarifado deveria exportar: %v", err)
	}
	if err := validarExportacaoProdutos("almoxarifados", nil); err != nil {
		t.Fatalf("visão por almoxarifado não deveria exigir um único almoxarifado: %v", err)
	}
}

func TestColunasExportacaoAlmoxarifadoSeparaCodigoEDescricao(t *testing.T) {
	colunas := colunasExportacao("almoxarifado")
	if len(colunas) != 2 || colunas[0].chave != "amx_codigo" || colunas[1].chave != "almox_desc" {
		t.Fatalf("almoxarifado deveria exportar código e descrição separados, veio %+v", colunas)
	}
	if colunas[0].titulo != "Código do almoxarifado" || colunas[1].titulo != "Descrição do almoxarifado" {
		t.Fatalf("títulos inesperados: %q e %q", colunas[0].titulo, colunas[1].titulo)
	}
}

func TestColunasExportacaoProdutoCompletoSeparaCodigoEDescricao(t *testing.T) {
	colunas := colunasExportacao("produto_completo")
	if len(colunas) != 2 || colunas[0].chave != "cprodutos" || colunas[1].chave != "descricao" {
		t.Fatalf("produto combinado deveria exportar código e descrição separados, veio %+v", colunas)
	}
	if colunas[0].titulo != "Código" || colunas[1].titulo != "Descrição" {
		t.Fatalf("títulos inesperados: %q e %q", colunas[0].titulo, colunas[1].titulo)
	}
}

func TestColunasExportacaoVisaoIncluiCamposObrigatorios(t *testing.T) {
	colunas := colunasExportacaoVisao("produto_completo,unidade", "almoxarifados")
	chaves := make([]string, 0, len(colunas))
	for _, coluna := range colunas {
		chaves = append(chaves, coluna.chave)
	}
	obrigatorias := []string{
		"cprodutos", "descricao", "unidade", "situacao",
		"grupo_codigo", "grupo_descricao", "subgrupo_codigo", "subgrupo_descricao",
		"amx_codigo", "almox_desc",
		"saldo_psga", "saldo_fho", "saldo_total",
	}
	for _, chave := range obrigatorias {
		if !contemChave(chaves, chave) {
			t.Fatalf("exportação deveria incluir %s, veio %v", chave, chaves)
		}
	}
	if contemChave(chaves, "produto_completo") || contemChave(chaves, "almoxarifado") {
		t.Fatalf("exportação não deve enviar as colunas combinadas: %v", chaves)
	}
}

func TestColunasExportacaoVisaoOrdemPadrao(t *testing.T) {
	colunas := colunasExportacaoVisao("produto_completo,grupo,subgrupo,unidade,almoxarifado,saldo_total", "almoxarifados")
	esperadas := []string{
		"cprodutos", "descricao", "unidade", "situacao",
		"grupo_codigo", "grupo_descricao", "subgrupo_codigo", "subgrupo_descricao",
		"amx_codigo", "almox_desc",
		"saldo_psga", "saldo_fho", "saldo_total",
	}
	if len(colunas) != len(esperadas) {
		t.Fatalf("esperava %d colunas, veio %d: %+v", len(esperadas), len(colunas), colunas)
	}
	for i, chave := range esperadas {
		if colunas[i].chave != chave {
			t.Fatalf("coluna %d deveria ser %s, veio %s", i, chave, colunas[i].chave)
		}
	}
}

func TestColunasExportacaoVisaoProdutosUnidadeDepoisDaDescricao(t *testing.T) {
	colunas := colunasExportacaoVisao("produto_completo,unidade,grupo,subgrupo", "produtos")
	if len(colunas) < 4 {
		t.Fatalf("exportação de produtos veio incompleta: %+v", colunas)
	}
	if colunas[0].chave != "cprodutos" || colunas[1].chave != "descricao" || colunas[2].chave != "unidade" || colunas[3].chave != "situacao" {
		t.Fatalf("Un. deveria ficar depois da descrição e Situação depois de Un.: %+v", colunas)
	}
	for _, coluna := range colunas {
		if coluna.chave == "amx_codigo" || coluna.chave == "almox_desc" || coluna.chave == "almoxarifado" {
			t.Fatalf("visão produtos não deve exportar almoxarifado: %+v", colunas)
		}
	}
}

func TestSituacaoPlanilha(t *testing.T) {
	if situacaoPlanilha(dto.EstoqueSaldo{}) != "Ativo" {
		t.Fatalf("produto ativo deveria exportar Ativo")
	}
	if situacaoPlanilha(dto.EstoqueSaldo{Inativo: true}) != "Inativo" {
		t.Fatalf("produto inativo deveria exportar Inativo")
	}
}

func contemChave(chaves []string, chave string) bool {
	for _, atual := range chaves {
		if atual == chave {
			return true
		}
	}
	return false
}

func TestColunasExportacaoUsaPedidoEIgnoraDesconhecida(t *testing.T) {
	colunas := colunasExportacao("descricao,cprodutos,inexistente,saldo_total")
	if len(colunas) != 3 {
		t.Fatalf("esperava 3 colunas válidas, veio %d", len(colunas))
	}
	if colunas[0].chave != "descricao" || colunas[1].chave != "cprodutos" || colunas[2].chave != "saldo_total" {
		t.Fatalf("colunas fora da ordem pedida: %+v", colunas)
	}
}

func TestColunasExportacaoSemPedidoUsaTodas(t *testing.T) {
	colunas := colunasExportacao("")
	if len(colunas) != len(colunasPlanilha) {
		t.Fatalf("sem pedido deveria exportar todas as colunas, veio %d", len(colunas))
	}
	if colunas[0].chave != "cprodutos" || colunas[1].chave != "descricao" || colunas[2].chave != "unidade" {
		t.Fatalf("ordem padrão deveria começar por código, descrição e Un.: %+v", colunas)
	}
	if colunas[len(colunas)-1].chave != "valor_total" {
		t.Fatalf("ordem padrão inesperada: %+v", colunas)
	}
}

func TestPlanilhaEstoqueGravaAlmoxarifadoSeparado(t *testing.T) {
	conteudo, err := planilhaEstoque([]dto.EstoqueSaldo{{
		CProdutos: "ABC",
		Descricao: "Parafuso",
		Unidade:   "UN",
		AmxCodigo: "101",
		AlmoxDesc: "Central",
	}}, colunasExportacaoVisao("produto_completo,unidade,almoxarifado", "almoxarifados"))
	if err != nil {
		t.Fatalf("gerar planilha: %v", err)
	}

	arquivo, err := excelize.OpenReader(bytes.NewReader(conteudo))
	if err != nil {
		t.Fatalf("abrir planilha: %v", err)
	}
	defer arquivo.Close()

	unidade, err := arquivo.GetCellValue("Estoque", "C1")
	if err != nil || unidade != "Un." {
		t.Fatalf("C1 deveria ser Un., veio %q (%v)", unidade, err)
	}
	situacao, err := arquivo.GetCellValue("Estoque", "D1")
	if err != nil || situacao != "Situação" {
		t.Fatalf("D1 deveria ser Situação, veio %q (%v)", situacao, err)
	}
	codigoAlmox, err := arquivo.GetCellValue("Estoque", "I1")
	if err != nil || codigoAlmox != "Código do almoxarifado" {
		t.Fatalf("I1 deveria ser Código do almoxarifado, veio %q (%v)", codigoAlmox, err)
	}
	descAlmox, err := arquivo.GetCellValue("Estoque", "J1")
	if err != nil || descAlmox != "Descrição do almoxarifado" {
		t.Fatalf("J1 deveria ser Descrição do almoxarifado, veio %q (%v)", descAlmox, err)
	}
	valorCodigo, err := arquivo.GetCellValue("Estoque", "I2")
	if err != nil || valorCodigo != "101" {
		t.Fatalf("código do almoxarifado deveria ser 101, veio %q (%v)", valorCodigo, err)
	}
	valorDesc, err := arquivo.GetCellValue("Estoque", "J2")
	if err != nil || valorDesc != "Central" {
		t.Fatalf("descrição do almoxarifado deveria ser Central, veio %q (%v)", valorDesc, err)
	}
}

func TestPlanilhaEstoqueGravaCabecalhoEValores(t *testing.T) {
	saldo := 12.5
	conteudo, err := planilhaEstoque([]dto.EstoqueSaldo{{
		CProdutos:  "ABC",
		Descricao:  "Parafuso",
		SaldoTotal: &saldo,
	}}, colunasExportacao("cprodutos,descricao,saldo_total"))
	if err != nil {
		t.Fatalf("gerar planilha: %v", err)
	}

	arquivo, err := excelize.OpenReader(bytes.NewReader(conteudo))
	if err != nil {
		t.Fatalf("abrir planilha: %v", err)
	}
	defer arquivo.Close()

	cabecalho, err := arquivo.GetCellValue("Estoque", "A1")
	if err != nil || cabecalho != "Código" {
		t.Fatalf("cabeçalho A1 deveria ser Código, veio %q (%v)", cabecalho, err)
	}
	produto, err := arquivo.GetCellValue("Estoque", "A2")
	if err != nil || produto != "ABC" {
		t.Fatalf("produto deveria ser ABC, veio %q (%v)", produto, err)
	}
	total, err := arquivo.GetCellValue("Estoque", "C2")
	if err != nil || total != "12,50" && total != "12.50" {
		t.Fatalf("saldo total deveria ser 12,50, veio %q (%v)", total, err)
	}
}

func TestLotesCodigosRespeitaLimite(t *testing.T) {
	codigos := []string{"A", "B", "C", "D", "E"}
	lotes := lotesCodigos(codigos, 2)
	if len(lotes) != 3 || len(lotes[0]) != 2 || len(lotes[2]) != 1 {
		t.Fatalf("lotes inesperados: %+v", lotes)
	}
}
