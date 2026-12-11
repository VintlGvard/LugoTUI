package runtime

import (
	"strconv"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestPaletteProjectionFollowsRegisteredBindings(t *testing.T) {
	handlers := map[string]func(*Runtime, map[string]any) error{"save": func(*Runtime, map[string]any) error { return nil }}
	r, err := LoadNode(widgets.CommandPalette("palette"), nil, handlers, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	r.RegisterKeyBindings(core.NewKeyBinding([]string{"Ctrl+S"}, "save", "Save").WithCategory("File"),
		core.NewKeyBinding([]string{"F8"}, "missing", "Unavailable"))
	n := r.Nodes["palette/commands"]
	ctx := r.visualContext()
	items := ctx.Items(n)
	if len(items) != 2 || items[0].(map[string]any)["disabled"] != false || items[1].(map[string]any)["disabled"] != true {
		t.Fatalf("unexpected projected commands: %v", items)
	}
	if &items[0] != &ctx.Items(n)[0] {
		t.Fatal("retained palette projection was rebuilt")
	}
	if !r.SetKeyBindingEnabled("save", false) || ctx.Items(n)[0].(map[string]any)["disabled"] != true {
		t.Fatal("palette did not observe the key registry update")
	}
}

func BenchmarkPaletteRetained(b *testing.B) {
	r, err := LoadNode(widgets.CommandPalette("palette"), nil, nil, true)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(r.Close)
	for i := range 256 {
		r.RegisterKeyBindings(core.NewKeyBinding(nil, "command"+strconv.Itoa(i), "Command"))
	}
	n := r.Nodes["palette/commands"]
	ctx := r.visualContext()
	if len(ctx.Items(n)) != 256 {
		b.Fatal("incomplete benchmark projection")
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = ctx.Items(n)
	}
}
