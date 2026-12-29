package card

import (
	"encoding/json"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
)

func normalizeValueFields(fields []string, legacy string) ([]string, error) {
	out := make([]string, 0, len(fields)+1)
	seen := map[string]bool{}

	appendField := func(raw string) error {
		name := strings.TrimSpace(raw)
		if name == "" {
			return nil
		}
		if len([]rune(name)) > maxFieldLen {
			return ErrCampoGraficoLongo
		}
		key := strings.ToLower(name)
		if seen[key] {
			return nil
		}
		seen[key] = true
		out = append(out, name)
		return nil
	}

	for _, field := range fields {
		if err := appendField(field); err != nil {
			return nil, err
		}
	}
	if len(out) == 0 {
		if err := appendField(legacy); err != nil {
			return nil, err
		}
	}
	if len(out) > maxValueFields {
		return nil, ErrSeriesDemais
	}
	return out, nil
}

func encodeValueFields(fields []string) string {
	if len(fields) == 0 {
		return ""
	}
	raw, err := json.Marshal(fields)
	if err != nil {
		return ""
	}
	return string(raw)
}

func DecodeValueFields(raw, legacy string) []string {
	return decodeValueFields(raw, legacy)
}

func decodeValueFields(raw, legacy string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed != "" {
		var fields []string
		if err := json.Unmarshal([]byte(trimmed), &fields); err == nil {
			normalized, err := normalizeValueFields(fields, "")
			if err == nil {
				return normalized
			}
		}
	}
	legacy = strings.TrimSpace(legacy)
	if legacy == "" {
		return nil
	}
	return []string{legacy}
}

func hydrateCard(item *dto.Card) {
	item.ValueFields = decodeValueFields(item.ValueFieldsRaw, item.ValueField)
	if item.ValueField == "" && len(item.ValueFields) > 0 {
		item.ValueField = item.ValueFields[0]
	}
}

func prepareCardFields(item *dto.Card) {
	item.ValueFieldsRaw = encodeValueFields(item.ValueFields)
	if len(item.ValueFields) > 0 {
		item.ValueField = item.ValueFields[0]
	} else {
		item.ValueField = ""
	}
}
