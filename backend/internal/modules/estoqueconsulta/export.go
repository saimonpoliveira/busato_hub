package estoqueconsulta

import (
	"fmt"
	"sort"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/xuri/excelize/v2"
)

type colunaPlanilha struct {
	chave  string
	titulo string
	valor  func(dto.EstoqueSaldo) any
}

var colunasPlanilha = []colunaPlanilha{
	{chave: "cprodutos", titulo: "Código", valor: func(item dto.EstoqueSaldo) any { return item.CProdutos }},
	{chave: "descricao", titulo: "Descrição", valor: func(item dto.EstoqueSaldo) any { return item.Descricao }},
	{chave: "unidade", titulo: "Un.", valor: func(item dto.EstoqueSaldo) any { return item.Unidade }},
	{chave: "situacao", titulo: "Situação", valor: func(item dto.EstoqueSaldo) any { return situacaoPlanilha(item) }},
	{chave: "grupo_codigo", titulo: "Código do grupo", valor: func(item dto.EstoqueSaldo) any { return item.GrupoCodigo }},
	{chave: "grupo_descricao", titulo: "Descrição do grupo", valor: func(item dto.EstoqueSaldo) any { return item.GrupoDescricao }},
	{chave: "subgrupo_codigo", titulo: "Código do subgrupo", valor: func(item dto.EstoqueSaldo) any { return item.SubgrupoCodigo }},
	{chave: "subgrupo_descricao", titulo: "Descrição do subgrupo", valor: func(item dto.EstoqueSaldo) any { return item.SubgrupoDescricao }},
	{chave: "amx_codigo", titulo: "Código do almoxarifado", valor: func(item dto.EstoqueSaldo) any { return item.AmxCodigo }},
	{chave: "almox_desc", titulo: "Descrição do almoxarifado", valor: func(item dto.EstoqueSaldo) any { return item.AlmoxDesc }},
	{chave: "sessao", titulo: "Sessão", valor: func(item dto.EstoqueSaldo) any { return item.Sessao }},
	{chave: "prateleira", titulo: "Prateleira", valor: func(item dto.EstoqueSaldo) any { return item.Prateleira }},
	{chave: "saldo_psga", titulo: "Saldo PF", valor: func(item dto.EstoqueSaldo) any { return numeroPlanilha(item.SaldoPSGA) }},
	{chave: "saldo_fho", titulo: "Saldo FHO", valor: func(item dto.EstoqueSaldo) any { return numeroPlanilha(item.SaldoFHO) }},
	{chave: "saldo_total", titulo: "Saldo total", valor: func(item dto.EstoqueSaldo) any { return numeroPlanilha(item.SaldoTotal) }},
	{chave: "valor_psga", titulo: "Valor PF", valor: func(item dto.EstoqueSaldo) any { return numeroPlanilha(item.ValorPSGA) }},
	{chave: "valor_fho", titulo: "Valor FHO", valor: func(item dto.EstoqueSaldo) any { return numeroPlanilha(item.ValorFHO) }},
	{chave: "valor_total", titulo: "Valor total", valor: func(item dto.EstoqueSaldo) any { return numeroPlanilha(item.ValorTotal) }},
}

var colunasExportacaoSempre = []string{
	"cprodutos",
	"descricao",
	"unidade",
	"situacao",
	"grupo_codigo",
	"grupo_descricao",
	"subgrupo_codigo",
	"subgrupo_descricao",
	"amx_codigo",
	"almox_desc",
	"saldo_psga",
	"saldo_fho",
	"saldo_total",
}

func validarExportacaoProdutos(visao string, almoxarifados []string) error {
	if visao != "produtos" {
		return nil
	}
	if len(almoxarifados) != 1 {
		return ErrExportacaoProdutosAlmox
	}
	return nil
}

func colunasExportacaoVisao(pedido, visao string) []colunaPlanilha {
	colunas := garantirColunas(colunasExportacao(pedido), colunasExportacaoSempre)
	colunas = ordenarColunasExportacao(colunas)
	if visao != "produtos" {
		return colunas
	}
	filtradas := make([]colunaPlanilha, 0, len(colunas))
	for _, coluna := range colunas {
		if coluna.chave == "almoxarifado" || coluna.chave == "amx_codigo" || coluna.chave == "almox_desc" || coluna.chave == "sessao" || coluna.chave == "prateleira" {
			continue
		}
		filtradas = append(filtradas, coluna)
	}
	if len(filtradas) == 0 {
		return colunasExportacaoVisao("", "produtos")
	}
	return filtradas
}

func expandirChaveExportacao(chave string) []string {
	switch chave {
	case "produto_completo":
		return []string{"cprodutos", "descricao"}
	case "grupo":
		return []string{"grupo_codigo", "grupo_descricao"}
	case "subgrupo":
		return []string{"subgrupo_codigo", "subgrupo_descricao"}
	case "almoxarifado":
		return []string{"amx_codigo", "almox_desc"}
	default:
		return []string{chave}
	}
}

func garantirColunas(colunas []colunaPlanilha, chaves []string) []colunaPlanilha {
	porChave := make(map[string]colunaPlanilha, len(colunasPlanilha))
	for _, coluna := range colunasPlanilha {
		porChave[coluna.chave] = coluna
	}
	vistas := make(map[string]struct{}, len(colunas))
	for _, coluna := range colunas {
		vistas[coluna.chave] = struct{}{}
	}
	for _, chave := range chaves {
		if _, ok := vistas[chave]; ok {
			continue
		}
		coluna, ok := porChave[chave]
		if !ok {
			continue
		}
		colunas = append(colunas, coluna)
		vistas[chave] = struct{}{}
	}
	return colunas
}

func situacaoPlanilha(item dto.EstoqueSaldo) string {
	if item.Inativo {
		return "Inativo"
	}
	return "Ativo"
}

func ordenarColunasExportacao(colunas []colunaPlanilha) []colunaPlanilha {
	posicao := make(map[string]int, len(colunasPlanilha))
	for i, coluna := range colunasPlanilha {
		posicao[coluna.chave] = i
	}
	ordenadas := append([]colunaPlanilha(nil), colunas...)
	sort.SliceStable(ordenadas, func(i, j int) bool {
		return posicao[ordenadas[i].chave] < posicao[ordenadas[j].chave]
	})
	return ordenadas
}

func colunasExportacao(pedido string) []colunaPlanilha {
	porChave := make(map[string]colunaPlanilha, len(colunasPlanilha))
	for _, coluna := range colunasPlanilha {
		porChave[coluna.chave] = coluna
	}
	if strings.TrimSpace(pedido) == "" {
		return append([]colunaPlanilha(nil), colunasPlanilha...)
	}

	vistas := make(map[string]struct{})
	colunas := make([]colunaPlanilha, 0, len(colunasPlanilha))
	for _, parte := range strings.Split(pedido, ",") {
		for _, chave := range expandirChaveExportacao(strings.ToLower(strings.TrimSpace(parte))) {
			coluna, ok := porChave[chave]
			if !ok {
				continue
			}
			if _, repetida := vistas[chave]; repetida {
				continue
			}
			vistas[chave] = struct{}{}
			colunas = append(colunas, coluna)
		}
	}
	if len(colunas) == 0 {
		return append([]colunaPlanilha(nil), colunasPlanilha...)
	}
	return colunas
}

func numeroPlanilha(valor *float64) any {
	if valor == nil {
		return nil
	}
	return *valor
}

func planilhaEstoque(items []dto.EstoqueSaldo, colunas []colunaPlanilha) ([]byte, error) {
	arquivo := excelize.NewFile()
	defer arquivo.Close()

	const planilha = "Estoque"
	if err := arquivo.SetSheetName("Sheet1", planilha); err != nil {
		return nil, fmt.Errorf("nomear planilha: %w", err)
	}

	estiloNumero, err := arquivo.NewStyle(&excelize.Style{NumFmt: 2})
	if err != nil {
		return nil, fmt.Errorf("estilo numérico: %w", err)
	}

	for i, coluna := range colunas {
		celula, err := excelize.CoordinatesToCellName(i+1, 1)
		if err != nil {
			return nil, err
		}
		if err := arquivo.SetCellValue(planilha, celula, coluna.titulo); err != nil {
			return nil, err
		}
	}

	for linha, item := range items {
		for i, coluna := range colunas {
			celula, err := excelize.CoordinatesToCellName(i+1, linha+2)
			if err != nil {
				return nil, err
			}
			valor := coluna.valor(item)
			if err := arquivo.SetCellValue(planilha, celula, valor); err != nil {
				return nil, err
			}
			if _, ok := valor.(float64); ok {
				if err := arquivo.SetCellStyle(planilha, celula, celula, estiloNumero); err != nil {
					return nil, err
				}
			}
		}
	}

	buffer, err := arquivo.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("gravar planilha: %w", err)
	}
	return buffer.Bytes(), nil
}
