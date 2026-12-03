package runtime

import (
	"encoding/json"
	"fmt"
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
		schema, hasSchema := def.Schema()
		if !ok || !hasSchema || schema.Type != s.Type || schema.RequiresID != s.RequiresID {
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

func TestPatchPreservesUnnamedLuaNodeIdentity(t *testing.T) {
	r, err := Load(`return { view = ui.column {
		id = "root",
		ui.text { text = "unnamed" },
		ui.text { id = "target", text = "before" }
	} }`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Patch("target", map[string]any{"text": "after"}); err != nil {
		t.Fatal(err)
	}
	if id := r.Root.Children[0].ID; id != "" {
		t.Fatalf("patching a sibling assigned unrelated ID %q", id)
	}
}

func TestSchemaValidationParityOnSupportedKinds(t *testing.T) {
	for _, tt := range []struct {
		kind, prop, badLua string
		bad                any
	}{
		{"text", "text", "true", true},
		{"button", "button_style", "true", true},
		{"input", "char_limit", "-1", -1},
		{"list", "items", "true", true},
		{"row", "gap", "'invalid'", "invalid"},
	} {
		t.Run(tt.kind, func(t *testing.T) {
			n := widgets.NewNode(tt.kind).SetID("target")
			if _, err := LoadNode(widgets.CloneNode(n).Prop(tt.prop, tt.bad), nil, nil, false); err == nil {
				t.Fatal("Go accepted invalid property")
			}
			src := fmt.Sprintf("return {view=ui.%s{id='target', %s=%s}}", tt.kind, tt.prop, tt.badLua)
			if _, err := Load(src); err == nil {
				t.Fatal("Lua accepted invalid property")
			}
			r, err := LoadNode(n, nil, nil, false)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			payload, err := json.Marshal(map[string]any{
				"revision": r.Revision,
				"operations": []map[string]any{{
					"op": "patch", "id": n.ID, "props": map[string]any{tt.prop: tt.bad},
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			revision := r.Revision
			if err := r.ApplyJSON(payload); err == nil || r.Revision != revision {
				t.Fatalf("IPC accepted invalid property or changed revision: err=%v revision=%d", err, r.Revision)
			}
		})
	}
}
