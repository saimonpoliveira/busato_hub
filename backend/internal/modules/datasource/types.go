package datasource

import "strings"

// Tipos de fonte de dados aceitos no cadastro. Os valores de banco seguem a
// nomenclatura usada em DB_DRIVER.
const (
	TypeSQLite    = "sqlite"
	TypePostgres  = "postgres"
	TypeSQLServer = "sqlserver"
	TypeOracle    = "oracle"
	TypeFirebird  = "firebird"
	TypeCSVFile   = "csv"
	TypeExcelFile = "excel"
	TypeJSONFile  = "json"
)

var supportedTypes = []string{
	TypeSQLite,
	TypePostgres,
	TypeSQLServer,
	TypeOracle,
	TypeFirebird,
	TypeCSVFile,
	TypeExcelFile,
	TypeJSONFile,
}

// Tipos que representam bancos SQL, ou seja, os que aceitam consulta ad hoc.
var sqlTypes = []string{
	TypeSQLite,
	TypePostgres,
	TypeSQLServer,
	TypeOracle,
	TypeFirebird,
}

func IsSQLType(value string) bool {
	for _, sqlType := range sqlTypes {
		if value == sqlType {
			return true
		}
	}
	return false
}

func normalizeType(value string) (string, bool) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	for _, supported := range supportedTypes {
		if normalized == supported {
			return normalized, true
		}
	}
	return "", false
}
