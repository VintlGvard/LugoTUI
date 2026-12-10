package core

import (
	"fmt"
	"strings"
)

type ChoiceOption struct {
	Value    string
	Label    string
	Disabled bool
}

func (o ChoiceOption) fields() map[string]any {
	return map[string]any{"value": o.Value, "label": o.Label, "disabled": o.Disabled}
}

func ParseChoiceOptions(raw any) ([]ChoiceOption, error) {
	var count int
	switch options := raw.(type) {
	case nil:
		return nil, nil
	case []string:
		count = len(options)
	case []any:
		count = len(options)
	case []ChoiceOption:
		count = len(options)
	default:
		return nil, fmt.Errorf("options must be an array")
	}
	if count > MaxNodes {
		return nil, fmt.Errorf("options exceed %d entries", MaxNodes)
	}
	seen := make(map[string]struct{}, count)
	result := make([]ChoiceOption, count)
	for i := range result {
		var option ChoiceOption
		switch options := raw.(type) {
		case []string:
			option.Value = options[i]
		case []ChoiceOption:
			option = options[i]
		case []any:
			var err error
			option, err = parseChoiceOption(options[i])
			if err != nil {
				return nil, fmt.Errorf("options[%d]: %w", i+1, err)
			}
		}
		if len(option.Value) == 0 || len(option.Value) > MaxIDBytes || strings.ContainsAny(option.Value, "\r\n") || strings.ContainsAny(option.Label, "\r\n") {
			return nil, fmt.Errorf("options[%d]: expected a nonempty bounded value and single-line label", i+1)
		}
		if _, exists := seen[option.Value]; exists {
			return nil, fmt.Errorf("options[%d]: duplicate value %q", i+1, option.Value)
		}
		seen[option.Value] = struct{}{}
		if option.Label == "" {
			option.Label = option.Value
		}
		result[i] = option
	}
	return result, nil
}

func parseChoiceOption(raw any) (ChoiceOption, error) {
	if value, ok := raw.(string); ok {
		return ChoiceOption{Value: value}, nil
	}
	fields, ok := raw.(map[string]any)
	if !ok {
		return ChoiceOption{}, fmt.Errorf("expected string or option object")
	}
	var result ChoiceOption
	for key, value := range fields {
		switch key {
		case "value", "label":
			s, ok := value.(string)
			if !ok {
				return ChoiceOption{}, fmt.Errorf("%s must be a string", key)
			}
			if key == "value" {
				result.Value = s
			} else {
				result.Label = s
			}
		case "disabled":
			if result.Disabled, ok = value.(bool); !ok {
				return ChoiceOption{}, fmt.Errorf("disabled must be a boolean")
			}
		default:
			return ChoiceOption{}, fmt.Errorf("unknown option field %q", key)
		}
	}
	return result, nil
}
