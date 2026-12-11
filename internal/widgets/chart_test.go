package widgets

import (
	"math"
	"testing"
)

func TestChartScaleAndOwnership(t *testing.T) {
	limit := math.MaxFloat64
	for _, tc := range []struct{ low, high, v, want float64 }{
		{-limit, limit, 0, 0.5},
		{-limit, limit, limit, 1},
		{-limit, -limit / 2, -limit, 0},
		{0, 0, 0, 0.5},
		{-4, -4, -4, 0.5},
	} {
		if got := chartFraction(tc.v, tc.low, tc.high); got != tc.want {
			t.Fatalf("scale %+v returned %v", tc, got)
		}
	}
	values := []float64{-limit, 0, limit}
	n := BarChart(values...).Labels("界", "é", "↑")
	d := chartProjection(n)
	values[0] = 6
	if d.low != -limit || d.high != limit || d.width != 2 || d.values[0] != -limit || chartProjection(n) != d {
		t.Fatal("expected an owned, cached projection in terminal columns")
	}
}

func BenchmarkChartProjection(b *testing.B) {
	n := Sparkline(make([]float64, 4096)...)
	b.Run("retained", func(b *testing.B) {
		chartProjection(n)
		b.ReportAllocs()
		for b.Loop() {
			chartProjection(n)
		}
	})
	b.Run("cold", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			n.Cache.LinesCacheData = nil
			chartProjection(n)
		}
	})
}
