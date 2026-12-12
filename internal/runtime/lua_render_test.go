package runtime

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestLuaRenderMemoStateResizeRollback(t *testing.T) {
	r, err := LoadWithConfig(`
local ui = require("ui")
local count = 0
return {
  api_version = 1,
  render = function(state)
    if state.mode == "loop" then while true do end end
    local w = ui.viewport_size()
    local memo = ui.memo("section." .. (state.key or "a"), function()
      count = count + 1
      return ui.text{ id = "section", text = tostring(count) }
    end)
    if state.mode == "invalid" or w == 10 then return ui.column{memo, memo} end
    if state.mode == "write" then ui.set("unsafe", true) end
    local value = state.nested.value
    state.nested.value = "not in model"
    return ui.column{ memo, ui.input{id = "editor", bind = "draft"},
      ui.text{id = "label", text = value .. ":" .. w} }
  end,
  actions = { inspect = function() ui.set("calls", count) end,
    fail = function() ui.set("mode", "invalid"); ui.set("key", "c"); host.dispatch("discard") end },
}`, "render.lua", map[string]any{"nested": map[string]any{"value": "界"}}, nil, false, Viewport{Width: 30, Height: 10})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.SetFocus("editor"); err != nil {
		t.Fatal(err)
	}
	if err := r.Set("draft", "retained"); err != nil {
		t.Fatal(err)
	}
	section := r.Nodes["section"]
	text := func(id string) string { return widgets.Str(r.Nodes[id], "text", "") }
	if text("label") != "界:30" || text("section") != "1" || r.Data["nested"].(map[string]any)["value"] != "界" {
		t.Fatal("initial snapshot or memo hit is incorrect")
	}
	oldRoot, oldRevision := r.Root, r.Revision
	for mode, expected := range map[string]string{"loop": "context deadline exceeded", "invalid": "duplicate memo key", "write": "unavailable during render"} {
		if err := r.Set("mode", mode); err == nil || !strings.Contains(err.Error(), expected) {
			t.Fatalf("%s: %v", mode, err)
		}
		if r.Root != oldRoot || r.Revision != oldRevision || r.Data["mode"] != nil || r.Focus != "editor" {
			t.Fatalf("%s replaced the working snapshot", mode)
		}
	}
	if err := r.Action("fail", nil); err == nil || r.Data["key"] != nil || len(r.Events) != 0 {
		t.Fatalf("failed action/render: %v, %#v, %#v", err, r.Data, r.Events)
	}
	if err := r.Resize(10, 4); err == nil || r.Root != oldRoot {
		t.Fatalf("failed resize lost working tree: %v", err)
	}
	if err := r.Resize(42, 8); err != nil || r.Nodes["section"] != section || text("label") != "界:42" {
		t.Fatalf("memo or resize recovery: %v", err)
	}
	if err := r.Set("key", "c"); err != nil || text("section") != "2" || r.State["editor"].Value != "retained" {
		t.Fatalf("memo miss or state preservation: %v", err)
	}
}

func TestLuaMemoBoundRollbackWithDrag(t *testing.T) {
	for _, drag := range []bool{false, true} {
		t.Run(fmt.Sprintf("drag=%t", drag), func(t *testing.T) {
			r, err := LoadWithConfig(`
local calls = 0
return {render = function(state)
  calls = calls + 1
  local edit = ui.memo("fixed", function() return ui.input{id="edit", bind="draft"} end)
  if state.draft == "bad" then error("reject draft") end
  return ui.column{edit, ui.text{id="count", text=tostring(calls)}}
end}`, "drag.lua", map[string]any{"draft": "initial"}, nil, false, Viewport{Width: 24, Height: 6})
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			if err := r.Layout(24, 6); err != nil {
				t.Fatal(err)
			}
			if drag {
				if err := r.Mouse(tcell.NewEventMouse(2, 0, tcell.Button1, 0)); err != nil || r.dragID != "edit" {
					t.Fatalf("capture: %q, %v", r.dragID, err)
				}
			}
			before, revision, capture := state.CloneStateMap(r.State), r.Revision, r.dragID
			editor, root := r.Nodes["edit"], r.Root
			set := func() error { return r.Set("draft", "bad") }
			update := func() error { return r.Update(map[string]any{"draft": "bad", "extra": true}) }
			nested := func() error { return r.Batch(func() error { return r.Batch(update) }) }
			for _, attempt := range []func() error{set, update, nested} {
				if err := attempt(); err == nil || !strings.Contains(err.Error(), "reject draft") {
					t.Fatalf("render: %v", err)
				}
				if r.Root != root || r.Revision != revision || r.dragID != capture || r.Data["draft"] != "initial" ||
					r.Data["extra"] != nil || !reflect.DeepEqual(before, state.CloneStateMap(r.State)) {
					t.Fatal("failed render modified committed state")
				}
			}
			if err := r.Set("draft", "next"); err != nil || r.Nodes["edit"] != editor ||
				r.State["edit"].Value != "next" || widgets.Str(r.Nodes["count"], "text", "") != "2" {
				t.Fatalf("retry lost memo, binding or Lua upvalue: %v", err)
			}
		})
	}
}

func TestLuaRenderWatchFailureKeepsOriginalCommit(t *testing.T) {
	r, err := Load(`
local ui = require("ui")
return {
  render = function(state)
    if state.invalid then return {type = "missing_widget"} end
    return ui.text{ id = "view", text = state.trigger or "initial" }
  end,
  watch = { trigger = function() ui.set("invalid", true); host.dispatch("discard") end },
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	err = r.Set("trigger", "committed")
	if err == nil || !strings.Contains(err.Error(), "action committed; watch") {
		t.Fatalf("missing watch diagnostic: %v", err)
	}
	if r.Data["trigger"] != "committed" || r.Data["invalid"] != nil || len(r.Events) != 0 ||
		widgets.Str(r.Nodes["view"], "text", "") != "committed" {
		t.Fatalf("watch render was not isolated: %#v", r.Data)
	}
}

func TestLuaRenderReloadClearsRejectedAndRetiredGenerations(t *testing.T) {
	const source = `
local ui = require("ui")
return { watch = {name = function() end}, styles = {card = {bold = true}},
  render = function() return ui.column{
    ui.text{id="heading",style="card"}, ui.memo("native", function() return ui.slot("native") end)
  } end }
`
	var built *Runtime
	r, err := LoadWithSlots(source, "", nil, nil, false, map[string]func(*Runtime) *widgets.Node{
		"native": func(rt *Runtime) *widgets.Node {
			built = rt
			return widgets.NewNode("input").SetID("editor").Bind("name")
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { r.Close() }()
	if err := r.Set("name", "界"); err != nil {
		t.Fatal(err)
	}
	checkDisposed := func(rt *Runtime) {
		t.Helper()
		if !rt.isClosed() || rt.L != nil || rt.luaRender != nil || rt.luaWatch.Functions != nil ||
			rt.luaStyles != nil || len(rt.memo.entries) != 0 || rt.Root != nil || rt.slotBuilders != nil {
			t.Fatal("disposed generation retains Lua state or render resources")
		}
	}
	bad := strings.Replace(source, `id="heading"`, `id="editor"`, 1)
	if next, err := r.Reload(bad); err == nil {
		next.Close()
		t.Fatal("duplicate ID in a slot candidate was accepted")
	}
	if built == r {
		t.Fatal("rejected candidate never reached slot validation")
	}
	checkDisposed(built)
	for range 100 {
		next, err := r.Reload(source)
		if err != nil {
			t.Fatal(err)
		}
		r.Close()
		checkDisposed(r)
		r = next
		if r.L == nil || r != built || r.Focus != "editor" || r.State["editor"].Value != "界" {
			t.Fatal("live generation lost its VM, focus or editor state")
		}
	}
}

func BenchmarkLuaRender(b *testing.B) {
	for _, mode := range []struct {
		name, subtree string
	}{
		{"full", "fixed()"},
		{"memo", `ui.memo("fixed", fixed)`},
	} {
		b.Run(mode.name, func(b *testing.B) {
			r, err := Load(fmt.Sprintf(`
local ui = require("ui")
local function fixed()
  local children = {}
  for i = 1, 200 do children[i] = ui.text{ text = "fixed " .. i } end
  return ui.column{ id = "fixed", children = children }
end
return { render = function(state)
  return ui.column{ %s, ui.text{ id = "counter", text = tostring(state.count) } }
end }`, mode.subtree))
			if err != nil {
				b.Fatal(err)
			}
			defer r.Close()
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				if err := r.Set("count", i); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func FuzzLuaRenderCandidateRollback(f *testing.F) {
	f.Add("heading", "stable")
	f.Add("界", "")
	f.Add("\x00\xff", "\n")
	f.Fuzz(func(t *testing.T, key, label string) {
		if len(key) > 256 || len(label) > 512 {
			return
		}
		r, err := Load(`
local ui = require("ui")
local serial = 0
return {
  styles = { card = {fg = "blue"} },
  render = function(state)
    return ui.memo(state.key or "initial", function()
      serial = serial + 1
      return ui.text{id="text", text=(state.label or "ok") .. serial, style=state.style or "card"}
    end)
  end,
  actions = { inspect = function() ui.set("serial", serial) end },
}`)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		r.Layout(30, 8)
		oldRoot, oldRevision := r.Root, r.Revision
		err = r.Update(map[string]any{"key": "trial." + key, "label": label, "style": "invalid"})
		if err == nil || r.Root != oldRoot || r.Revision != oldRevision || r.Data["key"] != nil {
			t.Fatalf("rejected candidate leaked: %v, %#v", err, r.Data)
		}
		if err := r.Action("inspect", nil); err != nil || r.Data["serial"] != float64(1) {
			t.Fatalf("rejected builder changed the Lua upvalue: %v, %#v", err, r.Data)
		}
		if len(key) < 120 {
			if err := r.Update(map[string]any{"key": "trial." + key, "label": label}); err != nil {
				t.Fatal(err)
			}
			if got := widgets.Str(r.Nodes["text"], "text", ""); got != label+"2" {
				t.Fatalf("accepted candidate text = %q", got)
			}
		}
	})
}
