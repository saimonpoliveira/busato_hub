package spessoas

import "strings"

const adiantamentoExistsClause = `
EXISTS (
    SELECT FPAGREC.RECNUM
    FROM FPAGREC
    WHERE FPAGREC.PES_CODIGO = SPESSOAS.PES_CODIGO
      AND FPAGREC.ST_ADIANTAMENTO = '1'
)`

func parseComAdiantamento(value string) bool {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "1", "true", "yes", "sim":
		return true
	default:
		return false
	}
}

func listWhereClause(term string, comAdiantamento bool) string {
	var parts []string

	if term != "" {
		parts = append(parts, `(
			RTRIM(PES_CODIGO) LIKE @p1
			OR RTRIM(NOME_FANTASIA) LIKE '%' + @p2 + '%'
		)`)
	}

	if comAdiantamento {
		parts = append(parts, adiantamentoExistsClause)
	}

	if len(parts) == 0 {
		return ""
	}

	return "WHERE " + strings.Join(parts, "\n\t\t\tAND ")
}

func getWhereClause(comAdiantamento bool) string {
	if comAdiantamento {
		return "WHERE PES_CODIGO = @p1 AND " + adiantamentoExistsClause
	}

	return "WHERE PES_CODIGO = @p1"
}
