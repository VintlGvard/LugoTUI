package runtime

import (
	"fmt"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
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
