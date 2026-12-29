package dataview

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/busato/hub/backend/internal/dto"
)

func rowMatches(
	row []any,
	index map[string]int,
	conditions []dto.DataViewStepCondition,
	matchMode string,
) (bool, error) {
	if len(conditions) == 0 {
		return true, nil
	}

	matched := 0
	for _, condition := range conditions {
		ok, err := evaluateCondition(row, index, condition)
		if err != nil {
			return false, err
		}
		if matchMode == MatchAny {
			if ok {
				return true, nil
			}
			continue
		}
		if !ok {
			return false, nil
		}
		matched++
	}
	if matchMode == MatchAny {
		return false, nil
	}
	return matched == len(conditions), nil
}

func evaluateCondition(row []any, index map[string]int, condition dto.DataViewStepCondition) (bool, error) {
	left, err := cellByName(row, index, condition.Field)
	if err != nil {
		return false, err
	}

	switch condition.Operator {
	case OpIsNull:
		return left == nil || left == "", nil
	case OpIsNotNull:
		return left != nil && left != "", nil
	}

	var right any
	if condition.ValueKind == ValueField {
		right, err = cellByName(row, index, condition.Value)
		if err != nil {
			return false, err
		}
	} else {
		right = condition.Value
	}

	switch condition.Operator {
	case "EQ":
		return compareEqual(left, right), nil
	case "NE":
		return !compareEqual(left, right), nil
	case "GT", "GE", "LT", "LE":
		cmp, ok := compareOrdered(left, right)
		if !ok {
			return false, nil
		}
		switch condition.Operator {
		case "GT":
			return cmp > 0, nil
		case "GE":
			return cmp >= 0, nil
		case "LT":
			return cmp < 0, nil
		case "LE":
			return cmp <= 0, nil
		}
	case "IN":
		return valueInList(left, right), nil
	case "NOT_IN":
		return !valueInList(left, right), nil
	case "LIKE":
		return likeMatch(fmt.Sprint(left), fmt.Sprint(right)), nil
	}
	return false, fmt.Errorf("%w: %s", ErrCondicaoOperadorInvalido, condition.Operator)
}

func valueInList(left, right any) bool {
	raw := strings.TrimSpace(fmt.Sprint(right))
	if raw == "" {
		return false
	}
	for _, part := range strings.Split(raw, ",") {
		if compareEqual(left, strings.TrimSpace(part)) {
			return true
		}
	}
	return false
}

func likeMatch(value, pattern string) bool {
	// % → .*  ;  _ → .  — sem regex completo, só os curingas SQL mais comuns.
	var b strings.Builder
	b.WriteByte('^')
	for _, r := range pattern {
		switch r {
		case '%':
			b.WriteString(".*")
		case '_':
			b.WriteByte('.')
		case '.', '+', '*', '?', '(', ')', '[', ']', '{', '}', '|', '^', '$', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('$')
	ok, err := regexp.MatchString("(?i)"+b.String(), value)
	return err == nil && ok
}

func compareEqual(left, right any) bool {
	if left == nil && right == nil {
		return true
	}
	if left == nil || right == nil {
		return false
	}
	if ln, lok := asFloat(left); lok {
		if rn, rok := asFloat(right); rok {
			return ln == rn
		}
	}
	return strings.EqualFold(strings.TrimSpace(fmt.Sprint(left)), strings.TrimSpace(fmt.Sprint(right)))
}

func compareOrdered(left, right any) (int, bool) {
	if ln, lok := asFloat(left); lok {
		if rn, rok := asFloat(right); rok {
			switch {
			case ln < rn:
				return -1, true
			case ln > rn:
				return 1, true
			default:
				return 0, true
			}
		}
	}
	if lt, lok := asTime(left); lok {
		if rt, rok := asTime(right); rok {
			switch {
			case lt.Before(rt):
				return -1, true
			case lt.After(rt):
				return 1, true
			default:
				return 0, true
			}
		}
	}
	ls := strings.TrimSpace(fmt.Sprint(left))
	rs := strings.TrimSpace(fmt.Sprint(right))
	return strings.Compare(strings.ToLower(ls), strings.ToLower(rs)), true
}

func asFloat(value any) (float64, bool) {
	switch typed := value.(type) {
	case nil:
		return 0, false
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case int32:
		return float64(typed), true
	case uint64:
		return float64(typed), true
	case jsonNumber:
		f, err := typed.Float64()
		return f, err == nil
	default:
		text := strings.TrimSpace(fmt.Sprint(value))
		if text == "" {
			return 0, false
		}
		f, err := strconv.ParseFloat(text, 64)
		return f, err == nil
	}
}

// jsonNumber cobre encoding/json.Number sem importar o pacote só por isso.
type jsonNumber interface {
	Float64() (float64, error)
}

func asTime(value any) (time.Time, bool) {
	switch typed := value.(type) {
	case time.Time:
		return typed, true
	case string:
		for _, layout := range []string{time.RFC3339, "2006-01-02", "2006-01-02 15:04:05"} {
			if t, err := time.Parse(layout, typed); err == nil {
				return t, true
			}
		}
	}
	return time.Time{}, false
}

func normalizeCompareKey(value any) string {
	if value == nil {
		return ""
	}
	if n, ok := asFloat(value); ok {
		return strconv.FormatFloat(n, 'f', -1, 64)
	}
	return strings.ToLower(strings.TrimSpace(fmt.Sprint(value)))
}

func castValue(value any, dataType string) any {
	if value == nil || strings.TrimSpace(dataType) == "" {
		return value
	}
	switch strings.ToUpper(dataType) {
	case "TEXT":
		return fmt.Sprint(value)
	case "INTEGER":
		if n, ok := asFloat(value); ok {
			return int64(n)
		}
		return value
	case "DECIMAL":
		if n, ok := asFloat(value); ok {
			return n
		}
		return value
	case "BOOLEAN":
		switch strings.ToLower(strings.TrimSpace(fmt.Sprint(value))) {
		case "1", "true", "t", "yes", "y", "s", "sim":
			return true
		case "0", "false", "f", "no", "n", "nao", "não":
			return false
		default:
			return value
		}
	case "DATE":
		if t, ok := asTime(value); ok {
			return t.Format("2006-01-02")
		}
		return value
	case "DATETIME":
		if t, ok := asTime(value); ok {
			return t.Format(time.RFC3339)
		}
		return value
	default:
		return value
	}
}
