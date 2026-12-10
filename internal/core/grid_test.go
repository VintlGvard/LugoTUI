package core

import (
	"math"
	"testing"
)

func TestGridTrackSchema(t *testing.T) {
	var total int
	if err := ValidateProp("grid", "grid_columns", []any{0, "33.3%", "auto", "2.5fr"}, &total); err != nil || total != 14 {
		t.Fatalf("valid tracks: total=%d, error=%v", total, err)
	}
	for _, bad := range []any{-1, math.NaN(), math.Inf(1), "-1%", "101%", "0fr", "NaNfr", "bogus", map[string]any{}, nil} {
		if err := ValidateProp("grid", "grid_rows", []any{bad}, nil); err == nil {
			t.Errorf("accepted invalid grid track %#v", bad)
		}
	}
	if err := ValidateProp("grid", "grid_rows", make([]any, maxGridTracks+1), nil); err == nil {
		t.Fatal("accepted too many declared tracks")
	}
	if err := ValidateProp("row", "flex_wrap", "true", nil); err == nil {
		t.Fatal("accepted string flex_wrap")
	}
}
