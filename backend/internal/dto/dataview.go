package dto

// DataView descreve o que o Hub entrega ao usuário. Os campos de configuração
// variam conforme Type: SQL_QUERY e CSV usam DatasourceID, PYTHON usa
// ScriptID, REST usa Endpoint e HTTPMethod, e PIPELINE se configura nas etapas.
type DataView struct {
	ID           int    `json:"id" db:"id"`
	Name         string `json:"name" db:"name"`
	Description  string `json:"description" db:"description"`
	Type         string `json:"type" db:"type"`
	DatasourceID *int   `json:"datasource_id" db:"datasource_id"`
	ScriptID     *int   `json:"script_id" db:"script_id"`
	Endpoint     string `json:"endpoint" db:"endpoint"`
	HTTPMethod   string `json:"http_method" db:"http_method"`
}

type DataViewCreateRequest struct {
	Name         string `json:"name" binding:"required,max=200"`
	Description  string `json:"description" binding:"max=500"`
	Type         string `json:"type" binding:"required"`
	DatasourceID *int   `json:"datasource_id"`
	ScriptID     *int   `json:"script_id"`
	Endpoint     string `json:"endpoint" binding:"max=500"`
	HTTPMethod   string `json:"http_method" binding:"max=10"`
}

type DataViewUpdateRequest struct {
	Name         string `json:"name" binding:"required,max=200"`
	Description  string `json:"description" binding:"max=500"`
	Type         string `json:"type" binding:"required"`
	DatasourceID *int   `json:"datasource_id"`
	ScriptID     *int   `json:"script_id"`
	Endpoint     string `json:"endpoint" binding:"max=500"`
	HTTPMethod   string `json:"http_method" binding:"max=10"`
}

// DataViewExecuteRequest limita as linhas devolvidas. Zero usa o padrão do
// executor de consultas SQL.
type DataViewExecuteRequest struct {
	MaxRows int `json:"max_rows"`
}

// DataViewStep é uma etapa da visão do tipo PIPELINE, executada na ordem de
// StepOrder. Cada tipo de etapa usa um subconjunto dos campos: EXTRACT lê
// TableName da fonte, SQL roda ScriptID, JOIN combina InputName com RightInput
// por chave, UNION empilha InputName com RightInput, FILTER e TRANSFORM
// processam InputName, e LOAD grava em TableName. As colunas e as comparações
// da etapa ficam em DataViewStepField e DataViewStepCondition.
type DataViewStep struct {
	ID                int    `json:"id" db:"id"`
	DataViewID        int    `json:"dataview_id" db:"dataview_id"`
	StepOrder         int    `json:"step_order" db:"step_order"`
	Name              string `json:"name" db:"name"`
	StepType          string `json:"step_type" db:"step_type"`
	DatasourceID      *int   `json:"datasource_id" db:"datasource_id"`
	ScriptID          *int   `json:"script_id" db:"script_id"`
	InputName         string `json:"input_name" db:"input_name"`
	RightInput        string `json:"right_input" db:"right_input"`
	OutputName        string `json:"output_name" db:"output_name"`
	TableName         string `json:"table_name" db:"table_name"`
	IncrementalColumn string `json:"incremental_column" db:"incremental_column"`
	LookbackDays      *int   `json:"lookback_days" db:"lookback_days"`
	JoinKind          string `json:"join_kind" db:"join_kind"`
	MatchMode         string `json:"match_mode" db:"match_mode"`
	UnionMode         string `json:"union_mode" db:"union_mode"`
	LoadMode          string `json:"load_mode" db:"load_mode"`
	Enabled           bool   `json:"enabled" db:"enabled"`
}

// DataViewStepCreateRequest usa a próxima posição livre quando StepOrder não é
// informado, e considera a etapa ativa quando Enabled é nulo.
type DataViewStepCreateRequest struct {
	DataViewID        int    `json:"dataview_id" binding:"required"`
	StepOrder         int    `json:"step_order"`
	Name              string `json:"name" binding:"required,max=200"`
	StepType          string `json:"step_type" binding:"required"`
	DatasourceID      *int   `json:"datasource_id"`
	ScriptID          *int   `json:"script_id"`
	InputName         string `json:"input_name" binding:"max=200"`
	RightInput        string `json:"right_input" binding:"max=200"`
	OutputName        string `json:"output_name" binding:"max=200"`
	TableName         string `json:"table_name" binding:"max=200"`
	IncrementalColumn string `json:"incremental_column" binding:"max=100"`
	LookbackDays      *int   `json:"lookback_days"`
	JoinKind          string `json:"join_kind" binding:"max=10"`
	MatchMode         string `json:"match_mode" binding:"max=10"`
	UnionMode         string `json:"union_mode" binding:"max=10"`
	LoadMode          string `json:"load_mode" binding:"max=10"`
	Enabled           *bool  `json:"enabled"`
}

type DataViewStepUpdateRequest struct {
	StepOrder         int    `json:"step_order"`
	Name              string `json:"name" binding:"required,max=200"`
	StepType          string `json:"step_type" binding:"required"`
	DatasourceID      *int   `json:"datasource_id"`
	ScriptID          *int   `json:"script_id"`
	InputName         string `json:"input_name" binding:"max=200"`
	RightInput        string `json:"right_input" binding:"max=200"`
	OutputName        string `json:"output_name" binding:"max=200"`
	TableName         string `json:"table_name" binding:"max=200"`
	IncrementalColumn string `json:"incremental_column" binding:"max=100"`
	LookbackDays      *int   `json:"lookback_days"`
	JoinKind          string `json:"join_kind" binding:"max=10"`
	MatchMode         string `json:"match_mode" binding:"max=10"`
	UnionMode         string `json:"union_mode" binding:"max=10"`
	LoadMode          string `json:"load_mode" binding:"max=10"`
	Enabled           *bool  `json:"enabled"`
}

// DataViewStepField é uma coluna manipulada pela etapa: lida no EXTRACT,
// renomeada, convertida ou calculada no TRANSFORM, gravada no LOAD. IsKey marca
// as colunas que identificam o registro no destino.
type DataViewStepField struct {
	ID          int    `json:"id" db:"id"`
	StepID      int    `json:"step_id" db:"step_id"`
	Ordinal     int    `json:"ordinal" db:"ordinal"`
	SourceField string `json:"source_field" db:"source_field"`
	TargetField string `json:"target_field" db:"target_field"`
	DataType    string `json:"data_type" db:"data_type"`
	Expression  string `json:"expression" db:"expression"`
	IsKey       bool   `json:"is_key" db:"is_key"`
}

type DataViewStepFieldCreateRequest struct {
	StepID      int    `json:"step_id" binding:"required"`
	Ordinal     int    `json:"ordinal"`
	SourceField string `json:"source_field" binding:"max=100"`
	TargetField string `json:"target_field" binding:"max=100"`
	DataType    string `json:"data_type" binding:"max=20"`
	Expression  string `json:"expression" binding:"max=500"`
	IsKey       *bool  `json:"is_key"`
}

type DataViewStepFieldUpdateRequest struct {
	Ordinal     int    `json:"ordinal"`
	SourceField string `json:"source_field" binding:"max=100"`
	TargetField string `json:"target_field" binding:"max=100"`
	DataType    string `json:"data_type" binding:"max=20"`
	Expression  string `json:"expression" binding:"max=500"`
	IsKey       *bool  `json:"is_key"`
}

// DataViewStepCondition é uma comparação da etapa: condição do FILTER ou chave
// de junção do JOIN. ValueKind diz se Value é um literal ou o nome de outra
// coluna.
type DataViewStepCondition struct {
	ID        int    `json:"id" db:"id"`
	StepID    int    `json:"step_id" db:"step_id"`
	Ordinal   int    `json:"ordinal" db:"ordinal"`
	Field     string `json:"field" db:"field"`
	Operator  string `json:"operator" db:"operator"`
	ValueKind string `json:"value_kind" db:"value_kind"`
	Value     string `json:"value" db:"value"`
}

type DataViewStepConditionCreateRequest struct {
	StepID    int    `json:"step_id" binding:"required"`
	Ordinal   int    `json:"ordinal"`
	Field     string `json:"field" binding:"required,max=100"`
	Operator  string `json:"operator" binding:"required,max=20"`
	ValueKind string `json:"value_kind" binding:"max=10"`
	Value     string `json:"value" binding:"max=500"`
}

type DataViewStepConditionUpdateRequest struct {
	Ordinal   int    `json:"ordinal"`
	Field     string `json:"field" binding:"required,max=100"`
	Operator  string `json:"operator" binding:"required,max=20"`
	ValueKind string `json:"value_kind" binding:"max=10"`
	Value     string `json:"value" binding:"max=500"`
}
