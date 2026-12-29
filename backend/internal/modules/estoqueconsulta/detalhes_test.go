package estoqueconsulta

import (
	"strings"
	"testing"
)

func TestFiltroProdutoExato(t *testing.T) {
	where, args := filtroConsulta(ListParams{Situacao: "todos", Produto: "ABC123"})
	if !strings.Contains(where, "RTRIM(v.CPRODUTOS) = @produto") && !strings.Contains(where, "RTRIM(CPRODUTOS) = @produto") {
		t.Fatalf("detalhe deveria filtrar o produto exato: %s", where)
	}
	if len(args) != 1 {
		t.Fatalf("esperava o parâmetro do produto, veio %d", len(args))
	}
}

func TestFiltroProdutoVazioNaoFiltra(t *testing.T) {
	where, _ := filtroConsulta(ListParams{Situacao: "todos"})
	if strings.Contains(where, "@produto") {
		t.Fatalf("sem produto não deve filtrar CPRODUTOS exato: %s", where)
	}
}

func TestDetalhesComFiltroMostraAlmoxDoFiltroOuComSaldo(t *testing.T) {
	params := paramsDetalhes("usuario", "ABC")
	filtro := filtroAlmoxConsulta(params, "(AMX_CODIGO = '2')")
	if !strings.Contains(filtro, "(AMX_CODIGO = '2')") {
		t.Fatalf("detalhes deve manter os almoxarifados do filtro: %s", filtro)
	}
	if !strings.Contains(filtro, "ISNULL(SALDO_PSGA, 0) <> 0") || !strings.Contains(filtro, "ISNULL(SALDO_FHO, 0) <> 0") {
		t.Fatalf("detalhes deve incluir almoxarifado fora do filtro com saldo em qualquer base: %s", filtro)
	}
	if !strings.Contains(filtro, " OR ") {
		t.Fatalf("detalhes deve unir filtro e saldo com OR: %s", filtro)
	}
	params.FiltroAlmox = filtro
	where, _ := filtroConsulta(params)
	if !strings.Contains(where, "(AMX_CODIGO = '2')") || !strings.Contains(where, "ISNULL(SALDO_FHO, 0) <> 0") {
		t.Fatalf("consulta de detalhes deveria aplicar filtro ou saldo: %s", where)
	}
}

func TestDetalhesSemFiltroMostraTodosAlmoxarifados(t *testing.T) {
	params := paramsDetalhes("usuario", "ABC")
	if filtro := filtroAlmoxConsulta(params, ""); filtro != "" {
		t.Fatalf("sem filtro SUSRFILT os detalhes devem listar todos os almoxarifados: %s", filtro)
	}
}

func TestConsultaPrincipalMantemFiltroSUSRFILT(t *testing.T) {
	if filtro := filtroAlmoxConsulta(ListParams{}, "(AMX_CODIGO = '2')"); filtro != "(AMX_CODIGO = '2')" {
		t.Fatalf("consulta principal deve manter o filtro do usuário: %s", filtro)
	}
}
