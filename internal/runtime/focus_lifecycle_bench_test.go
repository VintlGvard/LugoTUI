package runtime

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func BenchmarkFocusLifecycleNavigation(b *testing.B) {
	for _, spec := range []struct {
		name string
		hook bool
	}{{"legacy_tab", false}, {"tab_with_hooks", true}} {
		b.Run(spec.name, func(b *testing.B) {
			a, z := widgets.Button("A").SetID("a"), widgets.Button("Z").SetID("z")
			if spec.hook {
				a.OnFocus("noop").OnBlur("noop")
				z.OnFocus("noop").OnBlur("noop")
			}
			r, err := LoadNode(widgets.Box(widgets.Modal("dialog", "Focus", a, z)), nil,
				map[string]GoActionFunc{"noop": func(*Runtime, map[string]any) error { return nil }}, false)
			if err != nil {
				b.Fatal(err)
			}
			defer r.Close()
			if err := r.Layout(40, 10); err != nil {
				b.Fatal(err)
			}
			if err := r.FlushFocusEvents(); err != nil {
				b.Fatal(err)
			}
			tab := tcell.NewEventKey(tcell.KeyTab, 0, 0)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if err := r.Key(tab); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
