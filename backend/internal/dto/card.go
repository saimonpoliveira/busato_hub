package dto

// Card é uma visualização reutilizável alimentada por uma visão de dados.
// Campos chart_* só valem para type CHART.
type Card struct {
	ID               int      `json:"id" db:"id"`
	Name             string   `json:"name" db:"name"`
	Description      string   `json:"description" db:"description"`
	Type             string   `json:"type" db:"type"`
	DataViewID       *int     `json:"dataview_id" db:"dataview_id"`
	ChartKind        string   `json:"chart_kind" db:"chart_kind"`
	ChartAggregation string   `json:"chart_aggregation" db:"chart_aggregation"`
	CategoryField    string   `json:"category_field" db:"category_field"`
	// ValueField é legado (primeira série). Preferir ValueFields.
	ValueField  string   `json:"value_field,omitempty" db:"value_field"`
	ValueFields []string `json:"value_fields" db:"-"`
	Enabled     bool     `json:"enabled" db:"enabled"`

	// ValueFieldsRaw guarda o JSON em z_card.value_fields.
	ValueFieldsRaw string `json:"-" db:"value_fields"`
}

type CardCreateRequest struct {
	Name             string   `json:"name" binding:"required,max=200"`
	Description      string   `json:"description" binding:"max=500"`
	Type             string   `json:"type" binding:"required"`
	DataViewID       *int     `json:"dataview_id"`
	ChartKind        string   `json:"chart_kind" binding:"max=20"`
	ChartAggregation string   `json:"chart_aggregation" binding:"max=20"`
	CategoryField    string   `json:"category_field" binding:"max=100"`
	ValueField       string   `json:"value_field" binding:"max=100"`
	ValueFields      []string `json:"value_fields"`
	Enabled          *bool    `json:"enabled"`
}

type CardUpdateRequest struct {
	Name             string   `json:"name" binding:"required,max=200"`
	Description      string   `json:"description" binding:"max=500"`
	Type             string   `json:"type" binding:"required"`
	DataViewID       *int     `json:"dataview_id"`
	ChartKind        string   `json:"chart_kind" binding:"max=20"`
	ChartAggregation string   `json:"chart_aggregation" binding:"max=20"`
	CategoryField    string   `json:"category_field" binding:"max=100"`
	ValueField       string   `json:"value_field" binding:"max=100"`
	ValueFields      []string `json:"value_fields"`
	Enabled          *bool    `json:"enabled"`
}
