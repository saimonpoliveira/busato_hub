package parse

import (
	"strconv"
	"strings"
)

// FinancialText converte texto financeiro (ex.: 209333,00 ou 1.234,56) em float64.
// Retorna ok=false quando o texto está vazio ou não representa um número válido.
func FinancialText(value string) (float64, bool) {
	cleaned := strings.TrimSpace(value)
	if cleaned == "" {
		return 0, false
	}

	// Formato brasileiro: ponto como milhar e vírgula como decimal.
	cleaned = strings.ReplaceAll(cleaned, ".", "")
	cleaned = strings.ReplaceAll(cleaned, ",", ".")

	parsed, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, false
	}

	return parsed, true
}

// FinancialTextPtr retorna ponteiro para o valor parseado ou nil quando inválido/vazio.
func FinancialTextPtr(value string) *float64 {
	parsed, ok := FinancialText(value)
	if !ok {
		return nil
	}
	return &parsed
}
