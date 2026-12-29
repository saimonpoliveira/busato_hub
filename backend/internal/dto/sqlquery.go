package dto

type SQLQueryRequest struct {
	DatasourceID int    `json:"datasource_id" binding:"required"`
	SQL          string `json:"sql" binding:"required"`
	MaxRows      int    `json:"max_rows"`
}

// SQLQueryResult carrega as colunas na ordem devolvida pelo banco e as linhas como
// vetores de valores. Vetor em vez de objeto porque consulta ad hoc pode repetir nome de
// coluna (SELECT a.id, b.id), o que um mapa por nome perderia.
type SQLQueryResult struct {
	Columns      []string `json:"columns"`
	Rows         [][]any  `json:"rows"`
	RowCount     int      `json:"row_count"`
	RowsAffected *int64   `json:"rows_affected,omitempty"`
	ElapsedMS    int64    `json:"elapsed_ms"`
	IsResultSet  bool     `json:"is_result_set"`
	// Truncated indica que o banco tinha mais linhas do que o limite pedido.
	Truncated bool `json:"truncated"`
}

type SQLSchemaObject struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Schema string `json:"schema,omitempty"`
}
