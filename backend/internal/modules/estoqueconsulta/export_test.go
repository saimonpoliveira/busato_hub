package estoqueconsulta

import (
	"bytes"
	"testing"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/xuri/excelize/v2"
)

func TestRotuloAlmoxarifadoJuntaCodigoEDescricao(t *testing.T) {
	rotulo := rotuloAlmoxarifado(dto.EstoqueSaldo{AmxCodigo: "101", AlmoxDesc: "Central"})
	if rotulo != "101 Central" {
		t.Fatalf("almoxarifado deveria juntar código e descrição, veio %q", rotulo)
	}
}

func TestColunasExportacaoProdutoCompleto(t *testing.T) {
	colunas := colunasExportacao("produto_completo")
	if len(colunas) != 1 || colunas[0].chave != "produto_completo" {
		t.Fatalf("esperava a coluna produto_completo, veio %+v", colunas)
	}
	if colunas[0].titulo != "Produto" {
		t.Fatalf("título da coluna combinada deveria ser Produto, veio %q", colunas[0].titulo)
	}
	valor := colunas[0].valor(dto.EstoqueSaldo{CProdutos: "ABC", Descricao: "Parafuso"})
	if valor != "ABC Parafuso" {
		t.Fatalf("produto combinado deveria juntar código e descrição, veio %q", valor)
	}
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
	if colunas[0].chave != "cprodutos" || colunas[len(colunas)-1].chave != "valor_total" {
		t.Fatalf("ordem padrão inesperada: %+v", colunas)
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
	if err != nil || cabecalho != "Produto" {
		t.Fatalf("cabeçalho A1 deveria ser Produto, veio %q (%v)", cabecalho, err)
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
