package runtime

import (
	"slices"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	scriptlua "github.com/VintlGvard/LugoTUI/internal/script/lua"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestSchemaParityAcrossCoreRegistryAndLua(t *testing.T) {
	schemas := core.ComponentSchemas()
	if len(schemas) != 23 {
		t.Fatalf("unexpected schema count: %d", len(schemas))
	}
	reg := widgets.DefaultRegistry()
	for _, s := range schemas {
		def, ok := reg.Lookup(s.Type)
		if !ok || def.Schema.Type != s.Type || def.Schema.RequiresID != s.RequiresID {
			t.Fatalf("registry schema mismatch for %q: ok=%v def=%+v", s.Type, ok, def)
		}
	}
	luaTypes := scriptlua.WidgetConstructors()
	slices.Sort(luaTypes)
	for _, typ := range luaTypes {
		if _, ok := core.LookupComponentSchema(typ); !ok {
			t.Fatalf("lua constructor %q missing from core schema", typ)
		}
	}
	for _, s := range schemas {
		if s.Type == "custom" {
			continue
		}
		if !slices.Contains(luaTypes, s.Type) {
			t.Fatalf("core schema component %q missing Lua constructor", s.Type)
		}
	}
}

func TestScopedIdentityPreservesStateAcrossReorderRemoveAndReload(t *testing.T) {
	renderView := func(order []string) *widgets.Node {
		rows := make([]*widgets.Node, 0, len(order))
		for _, itemID := range order {
			rows = append(rows, widgets.Input("", "type").SetID("name").Scope(itemID))
		}
		return widgets.Column(rows...).SetID("root")
	}

	items := []string{"row_a", "row_b", "row_c"}
	r, err := LoadViewFunc(func(*Runtime) *widgets.Node {
		return renderView(items)
	}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.SetFocus(widgets.ScopedID("row_b", "name")); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyRune, 'B', 0)); err != nil {
		t.Fatal(err)
	}
	if got := r.State[widgets.ScopedID("row_b", "name")].Value; got != "B" {
		t.Fatalf("before reorder value = %q, want B", got)
	}

	items = []string{"row_c", "row_a", "row_b"}
	if err := r.ReconcileTree(renderView(items)); err != nil {
		t.Fatal(err)
	}
	if got := r.State[widgets.ScopedID("row_b", "name")].Value; got != "B" {
		t.Fatalf("after reorder value = %q, want B", got)
	}
	if r.Focus != widgets.ScopedID("row_b", "name") {
		t.Fatalf("after reorder focus = %q, want row_b.name", r.Focus)
	}

	items = []string{"row_c", "row_b"}
	reloaded, err := r.Reload("")
	if err != nil {
		t.Fatal(err)
	}
	defer reloaded.Close()
	if got := reloaded.State[widgets.ScopedID("row_b", "name")].Value; got != "B" {
		t.Fatalf("after reload value = %q, want B", got)
	}
	if reloaded.Nodes[widgets.ScopedID("row_a", "name")] != nil {
		t.Fatal("removed scoped item still present after reload")
	}
}
