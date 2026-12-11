package core

import (
	"errors"
	"math"
)

func validateHighlightLines(value any) error {
	lines, ok := value.([]any)
	if !ok || len(lines) > MaxNodes {
		return errors.New("highlight_lines must be an array of at most 4096 line numbers")
	}
	for _, line := range lines {
		n, ok := FloatVal(line)
		if !ok || !(n >= 1 && n <= MaxText+1) || math.Trunc(n) != n {
			return errors.New("highlight_lines requires positive integer line numbers")
		}
	}
	return nil
}
