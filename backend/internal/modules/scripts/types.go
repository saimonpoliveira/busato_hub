package scripts

import "strings"

// Linguagens aceitas no cadastro de scripts.
const (
	TypeSQL    = "SQL"
	TypePython = "PYTHON"
)

var supportedTypes = []string{TypeSQL, TypePython}

// normalizeType assume SQL quando o tipo não é informado, para manter o
// comportamento dos scripts cadastrados antes da coluna existir.
func normalizeType(value string) (string, bool) {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	if normalized == "" {
		return TypeSQL, true
	}
	for _, supported := range supportedTypes {
		if normalized == supported {
			return normalized, true
		}
	}
	return "", false
}
