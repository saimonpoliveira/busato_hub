package dto

// DashboardBoard é o painel cadastrado em z_dashboard. O nome evita colisão com
// o DTO DashboardResponse da home estática do Hub.
type DashboardBoard struct {
	ID          int    `json:"id" db:"id"`
	Name        string `json:"name" db:"name"`
	Description string `json:"description" db:"description"`
	Enabled     bool   `json:"enabled" db:"enabled"`
}

type DashboardBoardCreateRequest struct {
	Name        string `json:"name" binding:"required,max=200"`
	Description string `json:"description" binding:"max=500"`
	Enabled     *bool  `json:"enabled"`
}

type DashboardBoardUpdateRequest struct {
	Name        string `json:"name" binding:"required,max=200"`
	Description string `json:"description" binding:"max=500"`
	Enabled     *bool  `json:"enabled"`
}

// Widget posiciona um card em um dashboard.
type Widget struct {
	ID          int    `json:"id" db:"id"`
	DashboardID int    `json:"dashboard_id" db:"dashboard_id"`
	CardID      int    `json:"card_id" db:"card_id"`
	Title       string `json:"title" db:"title"`
	Ordinal     int    `json:"ordinal" db:"ordinal"`
	Col         int    `json:"col" db:"col"`
	Row         int    `json:"row" db:"row"`
	ColSpan     int    `json:"col_span" db:"col_span"`
	RowSpan     int    `json:"row_span" db:"row_span"`
	Enabled     bool   `json:"enabled" db:"enabled"`
}

type WidgetCreateRequest struct {
	DashboardID int    `json:"dashboard_id" binding:"required"`
	CardID      int    `json:"card_id" binding:"required"`
	Title       string `json:"title" binding:"max=200"`
	Ordinal     int    `json:"ordinal"`
	Col         int    `json:"col"`
	Row         int    `json:"row"`
	ColSpan     int    `json:"col_span"`
	RowSpan     int    `json:"row_span"`
	Enabled     *bool  `json:"enabled"`
}

type WidgetUpdateRequest struct {
	CardID  int    `json:"card_id" binding:"required"`
	Title   string `json:"title" binding:"max=200"`
	Ordinal int    `json:"ordinal"`
	Col     int    `json:"col"`
	Row     int    `json:"row"`
	ColSpan int    `json:"col_span"`
	RowSpan int    `json:"row_span"`
	Enabled *bool  `json:"enabled"`
}

// DashboardView é o painel pronto para exibição: dashboard + widgets ativos
// com o card e o nome da visão de dados já resolvidos.
type DashboardView struct {
	ID          int                `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Widgets     []DashboardWidgetView `json:"widgets"`
}

// DashboardWidgetView é um widget na grade do painel.
type DashboardWidgetView struct {
	ID              int    `json:"id" db:"id"`
	Title           string `json:"title" db:"title"`
	Ordinal         int    `json:"ordinal" db:"ordinal"`
	Col             int    `json:"col" db:"col"`
	Row             int    `json:"row" db:"row"`
	ColSpan         int    `json:"col_span" db:"col_span"`
	RowSpan         int    `json:"row_span" db:"row_span"`
	CardID          int    `json:"card_id" db:"card_id"`
	CardName        string `json:"card_name" db:"card_name"`
	CardType        string `json:"card_type" db:"card_type"`
	CardDescription string `json:"card_description" db:"card_description"`
	ChartKind        string   `json:"chart_kind" db:"chart_kind"`
	ChartAggregation string   `json:"chart_aggregation" db:"chart_aggregation"`
	CategoryField    string   `json:"category_field" db:"category_field"`
	ValueField       string   `json:"value_field,omitempty" db:"value_field"`
	ValueFieldsRaw   string   `json:"-" db:"value_fields"`
	ValueFields      []string `json:"value_fields"`
	DataViewID       *int     `json:"dataview_id" db:"dataview_id"`
	DataViewName     string   `json:"dataview_name" db:"dataview_name"`
}
