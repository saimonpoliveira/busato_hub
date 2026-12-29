package dataview

import "strings"

// Tipos de visão de dados aceitos no cadastro.
const (
	TypeSQLQuery = "SQL_QUERY"
	TypePipeline = "PIPELINE"
	TypePython   = "PYTHON"
	TypeREST     = "REST"
	TypeCSV      = "CSV"
)

var supportedTypes = []string{
	TypeSQLQuery,
	TypePipeline,
	TypePython,
	TypeREST,
	TypeCSV,
}

// Tipos cuja origem é uma fonte de dados cadastrada.
var datasourceTypes = []string{TypeSQLQuery, TypeCSV}

// Tipos de etapa de um pipeline.
const (
	StepExtract   = "EXTRACT"
	StepSQL       = "SQL"
	StepTransform = "TRANSFORM"
	StepFilter    = "FILTER"
	StepJoin      = "JOIN"
	StepUnion     = "UNION"
	StepLoad      = "LOAD"
)

var supportedStepTypes = []string{
	StepExtract,
	StepSQL,
	StepTransform,
	StepFilter,
	StepJoin,
	StepUnion,
	StepLoad,
}

// Etapas que descrevem sua configuração em colunas (z_dataview_step_field) e
// etapas que a descrevem em comparações (z_dataview_step_condition).
var (
	fieldStepTypes     = []string{StepExtract, StepTransform, StepLoad}
	conditionStepTypes = []string{StepFilter, StepJoin}
)

// AcceptsFields informa se o tipo de etapa trabalha com lista de colunas.
func AcceptsFields(stepType string) bool {
	return contains(fieldStepTypes, stepType)
}

// AcceptsConditions informa se o tipo de etapa trabalha com comparações.
func AcceptsConditions(stepType string) bool {
	return contains(conditionStepTypes, stepType)
}

// Formas de combinar os dois lados de uma etapa JOIN.
const (
	JoinInner = "INNER"
	JoinLeft  = "LEFT"
	JoinRight = "RIGHT"
	JoinFull  = "FULL"
)

var supportedJoinKinds = []string{JoinInner, JoinLeft, JoinRight, JoinFull}

// Como as condições de uma etapa FILTER se combinam.
const (
	MatchAll = "ALL"
	MatchAny = "ANY"
)

var supportedMatchModes = []string{MatchAll, MatchAny}

// Como a etapa LOAD grava no destino.
const (
	LoadAppend  = "APPEND"
	LoadReplace = "REPLACE"
	LoadUpsert  = "UPSERT"
)

var supportedLoadModes = []string{LoadAppend, LoadReplace, LoadUpsert}

// Como a etapa UNION empilha os dois conjuntos.
const (
	UnionAll      = "ALL"
	UnionDistinct = "DISTINCT"
)

var supportedUnionModes = []string{UnionAll, UnionDistinct}

// Operadores de comparação. IS_NULL e IS_NOT_NULL dispensam valor.
const (
	OpIsNull    = "IS_NULL"
	OpIsNotNull = "IS_NOT_NULL"
)

var supportedOperators = []string{
	"EQ", "NE", "GT", "GE", "LT", "LE", "IN", "NOT_IN", "LIKE", OpIsNull, OpIsNotNull,
}

// Natureza do valor comparado: um literal digitado ou outra coluna.
const (
	ValueLiteral = "LITERAL"
	ValueField   = "FIELD"
)

var supportedValueKinds = []string{ValueLiteral, ValueField}

// Conversões aceitas em uma coluna de etapa TRANSFORM.
var supportedDataTypes = []string{"TEXT", "INTEGER", "DECIMAL", "DATE", "DATETIME", "BOOLEAN"}

var supportedHTTPMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

func normalizeType(value string) (string, bool) {
	return normalizeEnum(value, supportedTypes)
}

func normalizeStepType(value string) (string, bool) {
	return normalizeEnum(value, supportedStepTypes)
}

func normalizeHTTPMethod(value string) (string, bool) {
	return normalizeEnum(value, supportedHTTPMethods)
}

func normalizeJoinKind(value string) (string, bool) {
	return normalizeEnum(value, supportedJoinKinds)
}

func normalizeMatchMode(value string) (string, bool) {
	return normalizeEnum(value, supportedMatchModes)
}

func normalizeLoadMode(value string) (string, bool) {
	return normalizeEnum(value, supportedLoadModes)
}

func normalizeUnionMode(value string) (string, bool) {
	return normalizeEnum(value, supportedUnionModes)
}

func normalizeOperator(value string) (string, bool) {
	return normalizeEnum(value, supportedOperators)
}

func normalizeValueKind(value string) (string, bool) {
	return normalizeEnum(value, supportedValueKinds)
}

func normalizeDataType(value string) (string, bool) {
	return normalizeEnum(value, supportedDataTypes)
}

func normalizeEnum(value string, supported []string) (string, bool) {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	for _, candidate := range supported {
		if normalized == candidate {
			return normalized, true
		}
	}
	return "", false
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
