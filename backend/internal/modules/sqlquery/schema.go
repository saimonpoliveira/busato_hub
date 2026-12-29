package sqlquery

import (
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/datasource"
)

// schemaObjectsQuery devolve, por tipo de banco, a consulta que lista tabelas e views no
// formato (name, type, schema).
func schemaObjectsQuery(dsType string) (string, error) {
	switch dsType {
	case datasource.TypeSQLite:
		return `
			SELECT name, type, '' AS schema_name
			FROM sqlite_master
			WHERE type IN ('table', 'view')
			ORDER BY type, name
		`, nil
	case datasource.TypePostgres:
		return `
			SELECT table_name AS name,
			       CASE WHEN table_type = 'VIEW' THEN 'view' ELSE 'table' END AS type,
			       table_schema AS schema_name
			FROM information_schema.tables
			WHERE table_schema NOT IN ('pg_catalog', 'information_schema')
			  AND table_type IN ('BASE TABLE', 'VIEW')
			ORDER BY table_schema, table_name
		`, nil
	case datasource.TypeSQLServer:
		return `
			SELECT TABLE_NAME AS name,
			       CASE WHEN TABLE_TYPE = 'VIEW' THEN 'view' ELSE 'table' END AS type,
			       TABLE_SCHEMA AS schema_name
			FROM INFORMATION_SCHEMA.TABLES
			WHERE TABLE_TYPE IN ('BASE TABLE', 'VIEW')
			ORDER BY TABLE_SCHEMA, TABLE_NAME
		`, nil
	default:
		return "", fmt.Errorf("%w: %s", ErrSchemaNaoSuportado, dsType)
	}
}

// keepSchemaObject descarta linhas sem nome e as tabelas internas do SQLite.
func keepSchemaObject(object dto.SQLSchemaObject) bool {
	if object.Name == "" {
		return false
	}
	return !strings.HasPrefix(object.Name, "sqlite_")
}
