package estoqueconsulta

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/jmoiron/sqlx"
)

const (
	filtroAlmoxFileNumber = 1101
	campoAlmoxView        = "AMX_CODIGO"
)

var campoAlmoxar = regexp.MustCompile(`(?i)AALMOXAR\.AMX_CODIGO`)

func buscarFiltrosAlmox(ctx context.Context, db *sqlx.DB, databaseName, usuario string) ([]string, error) {
	usuario = strings.TrimSpace(usuario)
	if usuario == "" {
		return nil, fmt.Errorf("usuário não autenticado")
	}
	base, err := nomeBaseSQL(databaseName)
	if err != nil {
		return nil, err
	}
	if db == nil {
		return nil, fmt.Errorf("conexão para ler filtros de almoxarifado indisponível")
	}

	query := fmt.Sprintf(`
		SELECT CAST(f.FILTER AS varchar(max))
		FROM [%s].dbo.SUSRFILT u
		INNER JOIN [%s].dbo.SFILTER f
			ON RTRIM(f.SFIL_COD) = RTRIM(u.FILTER)
		WHERE UPPER(RTRIM(u.[USER])) = UPPER(@usuario)
		  AND u.NUMBERFILE = @arquivo
		  AND f.FILENUMBER = @arquivo
		ORDER BY u.RECNUM`, base, base)

	var filtros []string
	if err := db.SelectContext(ctx, &filtros, query,
		sql.Named("usuario", usuario),
		sql.Named("arquivo", filtroAlmoxFileNumber),
	); err != nil {
		return nil, fmt.Errorf("ler filtro de almoxarifado: %w", err)
	}
	return filtros, nil
}

func nomeBaseSQL(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "PSGA"
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			return "", fmt.Errorf("nome da base de filtros inválido")
		}
	}
	return name, nil
}

func combinarFiltrosAlmox(exprs []string) (string, error) {
	partes := make([]string, 0, len(exprs))
	for _, expr := range exprs {
		if strings.TrimSpace(expr) == "" {
			continue
		}
		reescrito, err := reescreverFiltroAlmox(expr)
		if err != nil {
			return "", err
		}
		partes = append(partes, reescrito)
	}
	switch len(partes) {
	case 0:
		return "", nil
	case 1:
		return partes[0], nil
	default:
		return "(" + strings.Join(partes, " OR ") + ")", nil
	}
}

func reescreverFiltroAlmox(expr string) (string, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return "", fmt.Errorf("filtro de almoxarifado vazio")
	}
	reescrito := campoAlmoxar.ReplaceAllString(expr, campoAlmoxView)
	if strings.Contains(strings.ToUpper(reescrito), "AALMOXAR") {
		return "", fmt.Errorf("filtro de almoxarifado referencia campo não suportado")
	}
	if !filtroAlmoxSeguro(reescrito) {
		return "", fmt.Errorf("filtro de almoxarifado inválido")
	}
	return "(" + reescrito + ")", nil
}

func filtroAlmoxSeguro(expr string) bool {
	i := 0
	nivel := 0
	viuCondicao := false
	for i < len(expr) {
		switch {
		case unicode.IsSpace(rune(expr[i])):
			i++
		case expr[i] == '(':
			nivel++
			i++
		case expr[i] == ')':
			nivel--
			if nivel < 0 {
				return false
			}
			i++
		case expr[i] == '\'':
			next, ok := lerLiteralSQL(expr, i)
			if !ok {
				return false
			}
			i = next
			viuCondicao = true
		case expr[i] >= '0' && expr[i] <= '9':
			for i < len(expr) && expr[i] >= '0' && expr[i] <= '9' {
				i++
			}
			viuCondicao = true
		case strings.HasPrefix(expr[i:], "<=") || strings.HasPrefix(expr[i:], ">=") || strings.HasPrefix(expr[i:], "<>"):
			i += 2
		case expr[i] == '=' || expr[i] == '<' || expr[i] == '>':
			i++
		default:
			palavra, next := lerPalavra(expr, i)
			if palavra == "" {
				return false
			}
			switch strings.ToUpper(palavra) {
			case "AND", "OR", "NOT":
			case campoAlmoxView:
				viuCondicao = true
			default:
				return false
			}
			i = next
		}
	}
	return nivel == 0 && viuCondicao
}

func lerLiteralSQL(expr string, start int) (int, bool) {
	i := start + 1
	for i < len(expr) {
		if expr[i] != '\'' {
			i++
			continue
		}
		if i+1 < len(expr) && expr[i+1] == '\'' {
			i += 2
			continue
		}
		return i + 1, true
	}
	return start, false
}

func lerPalavra(expr string, start int) (string, int) {
	i := start
	for i < len(expr) {
		r := rune(expr[i])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			break
		}
		i++
	}
	return expr[start:i], i
}
