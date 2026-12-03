package tui_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func BenchmarkFoundation(b *testing.B) {
	for _, size := range []int{8, 100, 1000, 4000} {
		buildTree := func(label string) *tui.Node {
			children := make([]*tui.Node, size)
			for i := range children {
				children[i] = tui.Text(label).SetID("item" + strconv.Itoa(i)).Height(1)
			}
			return tui.Column(children...).SetID("root")
		}
		a, z := buildTree("before"), buildTree("after")
		for _, scenario := range []struct {
			name string
			run  func(*tui.Runtime, int) error
		}{
			{"startup", func(_ *tui.Runtime, _ int) error {
				r, err := tui.LoadView(a)
				if err == nil {
					r.Close()
				}
				return err
			}},
			{"sparse-patch", func(r *tui.Runtime, i int) error {
				return r.Patch("item"+strconv.Itoa(size/2), map[string]any{"text": []string{"before", "after"}[i%2]})
			}},
			{"dense-replace", func(r *tui.Runtime, i int) error {
				return r.Replace("root", []*tui.Node{a, z}[i%2])
			}},
		} {
			b.Run(fmt.Sprintf("%d/%s", size, scenario.name), func(b *testing.B) {
				r, err := tui.LoadView(a)
				if err != nil {
					b.Fatal(err)
				}
				defer r.Close()
				samples := make([]time.Duration, min(b.N, 512))
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					start := time.Now()
					if err := scenario.run(r, i); err != nil {
						b.Fatal(err)
					}
					samples[i%len(samples)] = time.Since(start)
				}
				b.StopTimer()
				slices.Sort(samples)
				b.ReportMetric(float64(samples[(len(samples)*95+99)/100-1].Nanoseconds()), "p95-ns")
			})
		}
	}
}
