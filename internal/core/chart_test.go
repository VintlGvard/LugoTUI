package core

import (
	"math"
	"testing"
)

func TestChartPropertyRejectsInvalidSamplesAndLabels(t *testing.T) {
	for _, tc := range []struct {
		key   string
		value any
	}{
		{"values", []float64{math.NaN()}}, {"values", []float64{math.Inf(1)}},
		{"values", []any{false}}, {"values", make([]float64, maxChartSamples+1)},
		{"labels", []string{"a\nb"}}, {"labels", []any{false}},
	} {
		total := 0
		if err := ValidateProp("chart", tc.key, tc.value, &total); err == nil {
			t.Errorf("%s accepted invalid data of type %T", tc.key, tc.value)
		}
	}
}
