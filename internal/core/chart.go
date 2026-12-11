package core

import (
	"errors"
	"strings"
)

const maxChartSamples = 4096

func validateChartValues(value any) error {
	switch values := value.(type) {
	case []float64:
		if len(values) > maxChartSamples {
			break
		}
		for _, v := range values {
			if !Finite(v) {
				return errors.New("chart values must be finite numbers")
			}
		}
		return nil
	case []any:
		if len(values) > maxChartSamples {
			break
		}
		for _, item := range values {
			if v, ok := FloatVal(item); !ok || !Finite(v) {
				return errors.New("chart values must be finite numbers")
			}
		}
		return nil
	}
	return errors.New("values must be an array of at most 4096 numbers")
}

func validateChartLabels(value any) error {
	switch labels := value.(type) {
	case []string:
		if len(labels) <= maxChartSamples {
			for _, label := range labels {
				if strings.ContainsAny(label, "\r\n") {
					return errors.New("chart labels must be single-line strings")
				}
			}
			return nil
		}
	case []any:
		if len(labels) <= maxChartSamples {
			for _, item := range labels {
				if label, ok := item.(string); !ok || strings.ContainsAny(label, "\r\n") {
					return errors.New("chart labels must be single-line strings")
				}
			}
			return nil
		}
	}
	return errors.New("labels must be an array of at most 4096 strings")
}
