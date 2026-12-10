package runtime

import (
	"fmt"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func BenchmarkLegacyTreeCachedDraw(b *testing.B) {
	roots := make([]widgets.TreeItem, 512)
	for i := range roots {
		children := make([]widgets.TreeItem, 3)
		for j, name := range []string{"Київ", "界", "élan"} {
			children[j] = widgets.TreeItem{ID: fmt.Sprintf("%d-%d", i, j), Text: name}
		}
		roots[i] = widgets.TreeItem{ID: fmt.Sprint(i), Text: "Branch", Expanded: true, Children: children}
	}
	r, err := LoadNode(widgets.Tree(roots...).SetID("tree"), nil, nil, false)
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		b.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(48, 20)
	r.Draw(screen, "")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Draw(screen, "")
	}
}
