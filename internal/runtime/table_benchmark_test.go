package runtime

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func BenchmarkLegacyTableCachedDraw(b *testing.B) {
	rows := make([][]string, 2048)
	for i := range rows {
		rows[i] = []string{"Київ", "label élan", "界", "suffix"}
	}
	r, err := LoadNode(widgets.Table([]widgets.TableColumn{
		{Title: "A", Width: 8}, {Title: "B", Width: 20}, {Title: "C", Width: 5}, {Title: "D", Width: 12},
	}, rows).SetID("table"), nil, nil, false)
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
