package card

import "strings"

const (
	TypeMetric = "METRIC"
	TypeTable  = "TABLE"
	TypeChart  = "CHART"
	TypeList   = "LIST"
	TypePivot  = "PIVOT"
)

const (
	ChartBar        = "BAR"
	ChartBarStacked = "BAR_STACKED"
	ChartLine       = "LINE"
	ChartPie        = "PIE"
)

const (
	AggSum   = "SUM"
	AggCount = "COUNT"
	AggAvg   = "AVG"
	AggMax   = "MAX"
	AggMin   = "MIN"
)

const maxValueFields = 8

var supportedTypes = []string{TypeMetric, TypeTable, TypeChart, TypeList, TypePivot}

var supportedChartKinds = []string{ChartBar, ChartBarStacked, ChartLine, ChartPie}

var supportedAggregations = []string{AggSum, AggCount, AggAvg, AggMax, AggMin}

func normalizeType(value string) (string, bool) {
	return normalizeEnum(value, supportedTypes)
}

func normalizeChartKind(value string) (string, bool) {
	return normalizeEnum(value, supportedChartKinds)
}

func normalizeAggregation(value string) (string, bool) {
	return normalizeEnum(value, supportedAggregations)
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
