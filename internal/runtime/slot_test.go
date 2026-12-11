package runtime

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestSlotValidation(t *testing.T) {
	text := func(*Runtime) *widgets.Node { return widgets.NewNode("text") }
	tests := []struct {
		name, view, want string
		build            func(*Runtime) *widgets.Node
	}{
		{"unknown", `ui.slot("absent")`, `unknown slot "absent"`, text},
		{"duplicate", `ui.column{ui.slot("native"), ui.slot("native")}`, "duplicate slot", text},
		{"invalid name", `ui.slot("界")`, "slot name", text},
		{"invalid layout props", `ui.slot("native", {width=-1})`, "width", text},
		{"forged child", `{type="slot", name="native", ui.text{text="forged"}}`, "slot", text},
		{"forged callback", `ui.slot("native", {on_focus="action"})`, "on_focus", text},
		{"root ID collision", `ui.column{ui.slot("native"), ui.text{id="same"}}`, "duplicate id", func(*Runtime) *widgets.Node {
			return widgets.NewNode("text").SetID("same")
		}},
		{"wrapper ID collision", `ui.column{ui.slot("native"), ui.text{id="slot.native"}}`, "duplicate id", text},
		{"two Go slots collide", `ui.column{ui.slot("native"), ui.slot("other")}`, "duplicate id", func(*Runtime) *widgets.Node {
			return widgets.NewNode("text").SetID("same")
		}},
		{"nil subtree", `ui.slot("native")`, "returned nil", func(*Runtime) *widgets.Node { return nil }},
		{"panicking builder", `ui.slot("native")`, "builder panicked: boom", func(*Runtime) *widgets.Node {
			panic("boom")
		}},
		{"builder cannot mutate", `ui.slot("native")`, "mutation during render", func(rt *Runtime) *widgets.Node {
			if err := rt.Set("written", true); err != nil {
				panic(err)
			}
			return widgets.NewNode("text")
		}},
		{"nested Go declaration", `ui.slot("native")`, "cannot contain slot", func(*Runtime) *widgets.Node {
			return widgets.NewNode(core.SlotType).SetID("slot.other")
		}},
		{"unsupported callback", `ui.slot("native")`, "unsupported inline action", func(*Runtime) *widgets.Node {
			return widgets.NewNode("button").SetInlineAction("on_click", 42)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rt, err := LoadWithSlots(`return {view=`+tt.view+`}`, "", nil, nil, false,
				map[string]func(*Runtime) *widgets.Node{"native": tt.build, "other": tt.build})
			if err == nil {
				rt.Close()
				t.Fatal("invalid slot loaded")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("load error: %v, want %q", err, tt.want)
			}
		})
	}
}

func TestSlotCombinedTreeBudget(t *testing.T) {
	fanout := func(n int) func(*Runtime) *widgets.Node {
		return func(*Runtime) *widgets.Node {
			root := widgets.NewNode("column")
			for range n {
				root.Add(widgets.NewNode("text"))
			}
			return root
		}
	}
	t.Run("exactly max nodes", func(t *testing.T) {
		rt, err := LoadWithSlots(`return {view=ui.slot("native")}`, "", nil, nil, false,
			map[string]func(*Runtime) *widgets.Node{"native": fanout(core.MaxNodes - 2)})
		if err != nil {
			t.Fatal(err)
		}
		defer rt.Close()
		if len(rt.Nodes) != core.MaxNodes {
			t.Fatalf("indexed nodes: %d", len(rt.Nodes))
		}
	})
	t.Run("cumulative node budget", func(t *testing.T) {
		src := `return {view=ui.column{ui.slot("native"), ui.slot("other")}}`
		_, err := LoadWithSlots(src, "", nil, nil, false, map[string]func(*Runtime) *widgets.Node{
			"native": fanout(core.MaxNodes / 2), "other": fanout(core.MaxNodes / 2),
		})
		if err == nil || !strings.Contains(err.Error(), "tree exceeds limits") {
			t.Fatalf("combined budget error: %v", err)
		}
	})
	t.Run("combined depth", func(t *testing.T) {
		builder := func(*Runtime) *widgets.Node {
			root := widgets.NewNode("text")
			for range core.MaxDepth - 1 {
				root = widgets.NewNode("column", root)
			}
			return root
		}
		_, err := LoadWithSlots(`return {view=ui.column{ui.slot("native")}}`, "", nil, nil, false,
			map[string]func(*Runtime) *widgets.Node{"native": builder})
		if err == nil || !strings.Contains(err.Error(), "tree exceeds limits") {
			t.Fatalf("combined depth error: %v", err)
		}
	})
}

func TestSlotReloadIsolation(t *testing.T) {
	const source = `local calls=0
return {
  view=ui.column {id="root", ui.slot("native"), ui.text{id="status"}},
  actions={
    fail=function()
      calls=calls+1
      ui.set("value", "rejected")
      host.dispatch("rejected")
      ui.replace("slot.native", ui.slot("missing"))
    end,
    read=function() ui.set("calls", calls) end,
    patch=function() ui.patch("status", {text="patched"}) end
  }
}`
	const rejected = `ui.set("value","candidate")
return {view=ui.column{ui.slot("native"), ui.text{id="edit"}}}`
	const removed = `return {view=ui.input{id="fallback"}}`
	var built *Runtime
	var builds, blurs int
	builder := func(rt *Runtime) *widgets.Node {
		built = rt
		builds++
		return widgets.NewNode("column",
			widgets.NewNode("input").SetID("edit").OnBlurDo(func() { blurs++ }),
			widgets.NewNode("button").SetID("send").OnClickErr(func() error { return rt.Set("value", "native") }),
		)
	}
	rt, err := LoadWithSlots(source, "", nil, nil, false,
		map[string]func(*Runtime) *widgets.Node{"native": builder})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { rt.Close() }()
	if err := rt.FlushFocusEvents(); err != nil {
		t.Fatal(err)
	}
	if err := rt.Paste("a界"); err != nil {
		t.Fatal(err)
	}
	vm, native := rt.L, rt.Nodes["send"]
	revision := rt.Revision
	if err := rt.Action("fail", nil); err == nil || !strings.Contains(err.Error(), "unknown slot") {
		t.Fatalf("late slot error: %v", err)
	}
	if rt.L != vm || rt.Revision != revision || rt.Focus != "edit" || rt.Data["value"] != nil || len(rt.Events) != 0 {
		t.Fatalf("failed action changed runtime: rev=%d focus=%s data=%v events=%v", rt.Revision, rt.Focus, rt.Data, rt.Events)
	}
	if err := rt.Action("read", nil); err != nil || rt.Data["calls"] != float64(0) {
		t.Fatalf("Lua upvalue survived rollback: %v (%v)", rt.Data, err)
	}
	if err := rt.Action("patch", nil); err != nil || rt.Nodes["send"] != native {
		t.Fatalf("sparse Lua patch touched unchanged Go branch: %v", err)
	}
	if next, err := rt.Reload(rejected); err == nil {
		next.Close()
		t.Fatal("colliding candidate committed")
	}
	if built == rt || !built.isClosed() || built.L != nil || len(built.inlineActionKeys) != 0 || built.Root != nil {
		t.Fatal("rejected candidate retained live state or callbacks")
	}
	if rt.L != vm || rt.Data["value"] != nil || rt.State["edit"].Value != "a界" {
		t.Fatal("rejected reload damaged live runtime")
	}
	for i := range 100 {
		old := rt
		rt, err = old.Reload(source)
		if err != nil {
			rt = old
			t.Fatal(err)
		}
		old.Close()
		edit := rt.State["edit"]
		if rt.L == nil || old.L != nil || old.Root != nil || len(old.inlineActionKeys) != 0 ||
			builds != i+3 || built != rt || edit.Value != "a界" || edit.Cursor != 2 || rt.Focus != "edit" {
			t.Fatalf("reload %d did not preserve state or dispose old generation: edit=%+v focus=%q builds=%d", i, edit, rt.Focus, builds)
		}
	}
	if err := rt.Action("__inline:send:on_click", nil); err != nil || rt.Data["value"] != "native" {
		t.Fatalf("callback did not use new runtime: %v (%v)", rt.Data, err)
	}
	next, err := rt.Reload(removed)
	if err != nil {
		t.Fatal(err)
	}
	rt.Close()
	rt = next
	if err := rt.FlushFocusEvents(); err != nil || blurs != 0 || rt.Focus != "fallback" {
		t.Fatalf("reload called stale blur or retained old focus: focus=%q blurs=%d err=%v", rt.Focus, blurs, err)
	}
	if err := rt.ApplyJSON(fmt.Appendf(nil, `{"revision":%d,"operations":[{"op":"replace","id":"fallback","tree":{"id":"slot.native","type":"slot"}}]}`, rt.Revision)); err == nil {
		t.Fatal("IPC authored a slot")
	}
}

func TestSlotUnmountFlushesBlur(t *testing.T) {
	src := `return {
  view=ui.column{id="root", ui.slot("native"), ui.button{id="fallback"}},
  actions={remove=function() ui.replace("slot.native", ui.text{id="empty"}) end}
}`
	rt, err := LoadWithSlots(src, "", nil, nil, true, map[string]func(*Runtime) *widgets.Node{
		"native": func(rt *Runtime) *widgets.Node {
			return widgets.NewNode("input").SetID("edit").OnBlurErr(func() error {
				if rt.Nodes["edit"] != nil {
					return errors.New("blur ran before unmount commit")
				}
				return rt.Set("blurred", true)
			})
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	if err := rt.FlushFocusEvents(); err != nil {
		t.Fatal(err)
	}
	if err := rt.Action("remove", nil); err != nil || rt.Data["blurred"] != true || rt.Focus != "fallback" {
		t.Fatalf("unmount not committed before blur: focus=%s data=%v err=%v", rt.Focus, rt.Data, err)
	}
	if rt.hasAction("__inline:edit:on_blur") {
		t.Fatal("stale blur is still registered")
	}
}

func TestSlotEditorRollback(t *testing.T) {
	editErr := errors.New("edit rejected")
	rt, err := LoadWithSlots(`return {view=ui.slot("native")}`, "", map[string]any{"value": "a"}, nil, false,
		map[string]func(*Runtime) *widgets.Node{"native": func(rt *Runtime) *widgets.Node {
			return widgets.NewNode("input").SetID("edit").Bind("value").OnChangeTextErr(func(value string) error {
				if err := rt.Set("seen", value); err != nil {
					return err
				}
				rt.Emit("attempt", value)
				return editErr
			})
		}})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	before := *rt.State["edit"]
	revision := rt.Revision
	if err := rt.Paste("界"); !errors.Is(err, editErr) {
		t.Fatalf("paste error: %v", err)
	}
	after := rt.State["edit"]
	if after.Value != before.Value || after.Cursor != before.Cursor || len(after.Undo) != len(before.Undo) ||
		rt.Data["value"] != "a" || rt.Data["seen"] != nil || len(rt.Events) != 0 || rt.Revision != revision {
		t.Fatalf("failed Go on_change committed editor state, model, events or revision: edit=%+v data=%v", after, rt.Data)
	}
}
