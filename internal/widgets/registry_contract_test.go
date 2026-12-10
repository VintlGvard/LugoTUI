package widgets

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/gdamore/tcell/v2"
)

func TestBuiltinDefinitionsPaintAndActivate(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(20, 2)

	for _, kind := range []string{"text", "button"} {
		def, ok := DefaultRegistry().Lookup(kind)
		if !ok || def.Paint == nil {
			t.Fatalf("%s has no paint definition", kind)
		}
		n := NewNode(kind).SetID(kind).Text("Lugo").OnClick("ok")
		r := core.Rect{W: 20, H: 1}
		var command core.Command
		ctx := &Context{Command: func(c WidgetCommand) error { command = c.Command; return nil }}
		def.Paint(screen, n, ctx.Text(n), tcell.StyleDefault, r, r)
		column := 0
		if kind == "button" {
			column = 2
			if def.Handle == nil {
				t.Fatal("button has no key handler")
			}
			handled, err := def.Handle(ctx, n, tcell.NewEventKey(tcell.KeyEnter, 0, 0))
			if !handled || err != nil || command.ID != "ok" || command.NodeID != n.ID || command.Origin != core.OriginWidget {
				t.Fatalf("button activation: handled=%v error=%v command=%+v", handled, err, command)
			}
		}
		if got, _, _, _ := screen.GetContent(column, 0); got != 'L' {
			t.Fatalf("%s painted %q, want L", kind, got)
		}
	}
}
