package runtime

import (
	"strconv"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func BenchmarkTransactionBatchVsSequentialSet(b *testing.B) {
	buildRuntime := func(b *testing.B) *Runtime {
		b.Helper()
		r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
			children := make([]*widgets.Node, 64)
			for i := range children {
				children[i] = widgets.Text(rt.String("k"+strconv.Itoa(i%4), "v")).SetID("n" + strconv.Itoa(i))
			}
			return widgets.Column(children...).SetID("root")
		}, map[string]any{"k0": "a", "k1": "b", "k2": "c", "k3": "d"}, map[string]GoActionFunc{
			"noop": func(rt *Runtime, _ map[string]any) error {
				return rt.Set("k0", "x")
			},
		}, false)
		if err != nil {
			b.Fatal(err)
		}
		return r
	}

	b.Run("sequential_4xSet", func(b *testing.B) {
		r := buildRuntime(b)
		defer r.Close()
		vals := []string{"a", "b"}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			v := vals[i%2]
			if err := r.Set("k0", v); err != nil {
				b.Fatal(err)
			}
			if err := r.Set("k1", v); err != nil {
				b.Fatal(err)
			}
			if err := r.Set("k2", v); err != nil {
				b.Fatal(err)
			}
			if err := r.Set("k3", v); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("batch_4xSet", func(b *testing.B) {
		r := buildRuntime(b)
		defer r.Close()
		vals := []string{"a", "b"}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			v := vals[i%2]
			if err := r.Batch(func() error {
				if err := r.Set("k0", v); err != nil {
					return err
				}
				if err := r.Set("k1", v); err != nil {
					return err
				}
				if err := r.Set("k2", v); err != nil {
					return err
				}
				return r.Set("k3", v)
			}); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("action_transact", func(b *testing.B) {
		r := buildRuntime(b)
		defer r.Close()
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := r.Action("noop", nil); err != nil {
				b.Fatal(err)
			}
		}
	})
}
