package estoqueconsulta

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestViewAusenteReconheceVW(t *testing.T) {
	err := fmt.Errorf("Invalid object name 'dbo.VW_SALDO_PRODUTO_ALMOX_UNIFICADO'")
	if !viewAusente(err) {
		t.Fatal("deveria reconhecer view ausente")
	}
}

func TestAcessoNegadoReconhecePermissao(t *testing.T) {
	err := errors.New("The SELECT permission was denied on the object")
	if !acessoNegado(err) {
		t.Fatal("deveria reconhecer permissão negada")
	}
}

func TestAcessoNegadoReconheceBaseBI(t *testing.T) {
	err := errors.New(`mssql: The server principal "psgateste.adm.sistemas" is not able to access the database "PSGA_BI" under the current security context.`)
	if !acessoNegado(err) {
		t.Fatal("deveria reconhecer falta de acesso à PSGA_BI")
	}
}

func TestFiltroPadraoOcultaInativos(t *testing.T) {
	where, _ := filtroConsulta(ListParams{})
	if !strings.Contains(where, "ISNULL(INATIVO, 0) = 0") {
		t.Fatalf("consulta padrão deveria mostrar só ativos: %s", where)
	}
}

func TestFiltroSituacaoInativos(t *testing.T) {
	where, _ := filtroConsulta(ListParams{Situacao: "inativos"})
	if !strings.Contains(where, "ISNULL(INATIVO, 0) <> 0") {
		t.Fatalf("situação inativos deveria filtrar só inativos: %s", where)
	}
}

func TestFiltroAlmoxarifadosSelecionados(t *testing.T) {
	where, args := filtroConsulta(ListParams{
		Situacao:      "todos",
		Almoxarifados: []string{"101", "2"},
	})
	if !strings.Contains(where, "RTRIM(v.AMX_CODIGO) IN (@almox0, @almox1)") {
		t.Fatalf("filtro deveria aceitar vários almoxarifados: %s", where)
	}
	if len(args) != 2 {
		t.Fatalf("esperava 2 parâmetros de almoxarifado, veio %d", len(args))
	}
}

func TestFiltroSaldos(t *testing.T) {
	casos := []struct {
		saldo string
		quer  string
	}{
		{saldo: "com_saldo", quer: "ISNULL(SALDO_TOTAL, 0) <> 0"},
		{saldo: "pf", quer: "ISNULL(SALDO_PSGA, 0) <> 0"},
		{saldo: "fho", quer: "ISNULL(SALDO_FHO, 0) <> 0"},
		{saldo: "sem_saldo", quer: "ISNULL(SALDO_TOTAL, 0) = 0"},
		{saldo: "sem_pf", quer: "ISNULL(SALDO_PSGA, 0) = 0"},
		{saldo: "sem_fho", quer: "ISNULL(SALDO_FHO, 0) = 0"},
	}
	for _, caso := range casos {
		where, _ := filtroConsulta(ListParams{Situacao: "todos", Saldos: []string{caso.saldo}})
		if !strings.Contains(where, caso.quer) {
			t.Fatalf("saldo %s deveria filtrar %s: %s", caso.saldo, caso.quer, where)
		}
	}
	where, _ := filtroConsulta(ListParams{Situacao: "todos"})
	if strings.Contains(where, "SALDO_") {
		t.Fatalf("sem seleção de saldos não deve filtrar saldo: %s", where)
	}
}

func TestFiltroSaldosMultiplosCombinaComE(t *testing.T) {
	where, _ := filtroConsulta(ListParams{Situacao: "todos", Saldos: []string{"com_saldo", "pf", "sem_fho"}})
	if !strings.Contains(where, "ISNULL(SALDO_TOTAL, 0) <> 0") || !strings.Contains(where, "ISNULL(SALDO_PSGA, 0) <> 0") || !strings.Contains(where, "ISNULL(SALDO_FHO, 0) = 0") {
		t.Fatalf("saldos múltiplos deveriam exigir todas as condições: %s", where)
	}
}

func TestFiltroInativosIncluiQuandoPedido(t *testing.T) {
	where, args := filtroConsulta(ListParams{Situacao: "todos", Search: "parafuso"})
	if strings.Contains(where, "INATIVO") {
		t.Fatalf("situação todos não deve filtrar INATIVO: %s", where)
	}
	if !strings.Contains(where, "CPRODUTOS LIKE @busca0") || !strings.Contains(where, "DESCRICAO LIKE @busca0") {
		t.Fatalf("busca deveria permanecer em produto e descrição: %s", where)
	}
	if strings.Contains(where, "AMX_CODIGO") || strings.Contains(where, "ALMOX_DESC") {
		t.Fatalf("busca não deve incluir almoxarifado: %s", where)
	}
	if len(args) != 1 {
		t.Fatalf("esperava só o parâmetro de busca, veio %d", len(args))
	}
}

func TestFiltroBuscaTokenizadaExigeTodosOsTermos(t *testing.T) {
	where, args := filtroConsulta(ListParams{Situacao: "todos", Search: "parafuso  sextavado"})
	if !strings.Contains(where, "CPRODUTOS LIKE @busca0") || !strings.Contains(where, "DESCRICAO LIKE @busca0") {
		t.Fatalf("primeiro termo deveria buscar produto e descrição: %s", where)
	}
	if !strings.Contains(where, "CPRODUTOS LIKE @busca1") || !strings.Contains(where, "DESCRICAO LIKE @busca1") {
		t.Fatalf("segundo termo deveria buscar produto e descrição: %s", where)
	}
	if !strings.Contains(where, " AND ") {
		t.Fatalf("termos da busca deveriam ser combinados com AND: %s", where)
	}
	if strings.Contains(where, "AMX_CODIGO") || strings.Contains(where, "ALMOX_DESC") {
		t.Fatalf("busca tokenizada não deve incluir almoxarifado: %s", where)
	}
	if len(args) != 2 {
		t.Fatalf("esperava um parâmetro por termo, veio %d", len(args))
	}
}

func TestOrdemSemBuscaMantemAlfabetica(t *testing.T) {
	ordem, args := ordemConsulta(ListParams{})
	if ordem != "DESCRICAO, CPRODUTOS, AMX_CODIGO" {
		t.Fatalf("sem busca a ordem deveria permanecer alfabética: %s", ordem)
	}
	if len(args) != 0 {
		t.Fatalf("sem busca não deveria haver parâmetro de ordem, veio %d", len(args))
	}
}

func TestOrdemComBuscaPriorizaInicioDoTexto(t *testing.T) {
	ordem, args := ordemConsulta(ListParams{Search: "parafuso"})
	if !strings.Contains(ordem, "LIKE @ordemFrasePrefix") {
		t.Fatalf("busca deveria priorizar quem começa com o texto: %s", ordem)
	}
	if !strings.Contains(ordem, "LIKE @ordemFrasePalavra") {
		t.Fatalf("busca deveria priorizar palavra que começa com o termo: %s", ordem)
	}
	if !strings.Contains(ordem, "DESCRICAO, CPRODUTOS, AMX_CODIGO") {
		t.Fatalf("dentro do mesmo grau a ordem alfabética deveria permanecer: %s", ordem)
	}
	if len(args) != 2 {
		t.Fatalf("busca de um termo deveria ter 2 parâmetros de ordem, veio %d", len(args))
	}
}

func TestOrdemComVariosTermosUsaFraseEPrimeiroTermo(t *testing.T) {
	ordem, args := ordemConsulta(ListParams{Search: "parafuso 10mm"})
	if !strings.Contains(ordem, "LIKE @ordemFrasePrefix") || !strings.Contains(ordem, "LIKE @ordemTermoPrefix") {
		t.Fatalf("busca com vários termos deveria usar a frase e o primeiro termo: %s", ordem)
	}
	if len(args) != 4 {
		t.Fatalf("busca com vários termos deveria ter 4 parâmetros de ordem, veio %d", len(args))
	}
}

func TestFiltroConsultaGruposESubgrupos(t *testing.T) {
	where, args := filtroConsulta(ListParams{
		Situacao:       "todos",
		FiltroDatabase: "PSGA",
		Grupos:         []string{"02", "05"},
		Subgrupos:      []string{"0205"},
	})
	if !strings.Contains(where, "[PSGA].dbo.SPRODUTO") {
		t.Fatalf("filtro de grupo deveria consultar SPRODUTO: %s", where)
	}
	if !strings.Contains(where, "RTRIM(p.CGRUPO) IN (@grupo0, @grupo1)") {
		t.Fatalf("filtro deveria aceitar vários grupos: %s", where)
	}
	if !strings.Contains(where, "RTRIM(p.SGR_COD) IN (@subgrupo0)") {
		t.Fatalf("filtro deveria aceitar subgrupo: %s", where)
	}
	if len(args) != 3 {
		t.Fatalf("esperava 3 parâmetros de grupo/subgrupo, veio %d", len(args))
	}
}

func TestReescreverFiltroAlmoxTrocaCampoDaView(t *testing.T) {
	expr := "((AALMOXAR.AMX_CODIGO >= '101') AND (AALMOXAR.AMX_CODIGO <= '199') OR (AALMOXAR.AMX_CODIGO = '2'))"
	got, err := reescreverFiltroAlmox(expr)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToUpper(got), "AALMOXAR") {
		t.Fatalf("ainda referencia AALMOXAR: %s", got)
	}
	if !strings.Contains(got, "AMX_CODIGO >= '101'") || !strings.Contains(got, "AMX_CODIGO = '2'") {
		t.Fatalf("filtro reescrito divergente: %s", got)
	}
}

func TestReescreverFiltroAlmoxRejeitaSQLEstranho(t *testing.T) {
	if _, err := reescreverFiltroAlmox("AALMOXAR.AMX_CODIGO = '1'; DROP TABLE SFILTER"); err == nil {
		t.Fatal("deveria rejeitar filtro com comando extra")
	}
	if _, err := reescreverFiltroAlmox("SPRODUTOS.CODIGO = '1'"); err == nil {
		t.Fatal("deveria rejeitar filtro de outra tabela")
	}
}

func TestCombinarFiltrosAlmoxUsaOU(t *testing.T) {
	got, err := combinarFiltrosAlmox([]string{
		"(AALMOXAR.AMX_CODIGO = '2')",
		"(AALMOXAR.AMX_CODIGO = '3')",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, " OR ") {
		t.Fatalf("dois filtros deveriam ser unidos por OR: %s", got)
	}
}

func TestFiltroConsultaAplicaAlmoxarifado(t *testing.T) {
	where, _ := filtroConsulta(ListParams{FiltroAlmox: "(AMX_CODIGO = '2')"})
	if !strings.Contains(where, "(AMX_CODIGO = '2')") {
		t.Fatalf("consulta deveria aplicar o filtro de almoxarifado: %s", where)
	}
}

func TestFiltroAlmoxarifadosSelecionadosCombinaComFiltroDoUsuario(t *testing.T) {
	where, args := filtroConsulta(ListParams{
		Situacao:      "todos",
		FiltroAlmox:   "(AMX_CODIGO = '2' OR AMX_CODIGO = '3')",
		Almoxarifados: []string{"2"},
	})
	if !strings.Contains(where, "(AMX_CODIGO = '2' OR AMX_CODIGO = '3')") {
		t.Fatalf("consulta deveria manter o filtro do usuário: %s", where)
	}
	if !strings.Contains(where, "RTRIM(v.AMX_CODIGO) IN (@almox0)") {
		t.Fatalf("consulta deveria aplicar o almoxarifado escolhido: %s", where)
	}
	if len(args) != 1 {
		t.Fatalf("esperava 1 parâmetro de almoxarifado, veio %d", len(args))
	}
}

func TestRotuloGrupoUsaCodigoEDescricao(t *testing.T) {
	if got := rotuloGrupo("02", "DEFENSIVOS"); got != "02 DEFENSIVOS" {
		t.Fatalf("rótulo divergente: %q", got)
	}
	if got := rotuloGrupo("0205", ""); got != "0205" {
		t.Fatalf("sem descrição deveria manter o código: %q", got)
	}
}

func TestRedactPassword(t *testing.T) {
	got := redactPassword("login failed for user sa password s3cr3t", "s3cr3t")
	if got != "login failed for user sa password ****" {
		t.Fatalf("redação divergente: %q", got)
	}
}
