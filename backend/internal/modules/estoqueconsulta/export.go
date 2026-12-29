package estoqueconsulta

import (
	"fmt"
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
	{chave: "cprodutos", titulo: "Produto", valor: func(item dto.EstoqueSaldo) any { return item.CProdutos }},
	{chave: "descricao", titulo: "Descrição", valor: func(item dto.EstoqueSaldo) any { return item.Descricao }},
	{chave: "produto_completo", titulo: "Produto", valor: func(item dto.EstoqueSaldo) any { return rotuloProduto(item) }},
	{chave: "grupo", titulo: "Grupo", valor: func(item dto.EstoqueSaldo) any { return item.Grupo }},
	{chave: "subgrupo", titulo: "Sub-Grupo", valor: func(item dto.EstoqueSaldo) any { return item.Subgrupo }},
	{chave: "unidade", titulo: "Un.", valor: func(item dto.EstoqueSaldo) any { return item.Unidade }},
	{chave: "almoxarifado", titulo: "Almoxarifado", valor: func(item dto.EstoqueSaldo) any { return rotuloAlmoxarifado(item) }},
	{chave: "saldo_psga", titulo: "Saldo PF", valor: func(item dto.EstoqueSaldo) any { return numeroPlanilha(item.SaldoPSGA) }},
	{chave: "saldo_fho", titulo: "Saldo FHO", valor: func(item dto.EstoqueSaldo) any { return numeroPlanilha(item.SaldoFHO) }},
	{chave: "saldo_total", titulo: "Saldo total", valor: func(item dto.EstoqueSaldo) any { return numeroPlanilha(item.SaldoTotal) }},
	{chave: "valor_psga", titulo: "Valor PF", valor: func(item dto.EstoqueSaldo) any { return numeroPlanilha(item.ValorPSGA) }},
	{chave: "valor_fho", titulo: "Valor FHO", valor: func(item dto.EstoqueSaldo) any { return numeroPlanilha(item.ValorFHO) }},
	{chave: "valor_total", titulo: "Valor total", valor: func(item dto.EstoqueSaldo) any { return numeroPlanilha(item.ValorTotal) }},
}

func colunasExportacaoVisao(pedido, visao string) []colunaPlanilha {
	colunas := colunasExportacao(pedido)
	if visao != "produtos" {
		return colunas
	}
	filtradas := make([]colunaPlanilha, 0, len(colunas))
	for _, coluna := range colunas {
		if coluna.chave == "almoxarifado" || coluna.chave == "amx_codigo" || coluna.chave == "almox_desc" || strings.HasPrefix(coluna.chave, "saldo_") || strings.HasPrefix(coluna.chave, "valor_") {
			continue
		}
		filtradas = append(filtradas, coluna)
	}
	if len(filtradas) == 0 {
		return colunasExportacaoVisao("", "produtos")
	}
	return filtradas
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
		chave := strings.ToLower(strings.TrimSpace(parte))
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
	if len(colunas) == 0 {
		return append([]colunaPlanilha(nil), colunasPlanilha...)
	}
	return colunas
}

func rotuloProduto(item dto.EstoqueSaldo) string {
	codigo := strings.TrimSpace(item.CProdutos)
	descricao := strings.TrimSpace(item.Descricao)
	if codigo != "" && descricao != "" {
		return codigo + " " + descricao
	}
	if codigo != "" {
		return codigo
	}
	return descricao
}

func rotuloAlmoxarifado(item dto.EstoqueSaldo) string {
	codigo := strings.TrimSpace(item.AmxCodigo)
	descricao := strings.TrimSpace(item.AlmoxDesc)
	if codigo != "" && descricao != "" {
		return codigo + " " + descricao
	}
	if codigo != "" {
		return codigo
	}
	return descricao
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
