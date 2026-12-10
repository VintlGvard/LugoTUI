package runtime

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestFocusLifecycleBoundsReentrantHandlers(t *testing.T) {
	var calls []string
	r, err := LoadNode(widgets.Column(
		widgets.Button("A").SetID("a").OnFocus("to_b"),
		widgets.Button("B").SetID("b").OnFocus("to_a"),
	), nil, map[string]GoActionFunc{
		"to_a": func(rt *Runtime, _ map[string]any) error { return rt.SetFocus("a") },
		"to_b": func(rt *Runtime, _ map[string]any) error { return rt.SetFocus("b") },
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.SetCommandGuard(func(cmd core.Command) error {
		if cmd.Origin != core.OriginFocus || cmd.Payload["id"] != cmd.NodeID || cmd.Payload["focus"] != cmd.Focus {
			t.Fatalf("unexpected focus command %+v", cmd)
		}
		calls = append(calls, cmd.NodeID)
		return nil
	})
	if err := r.FlushFocusEvents(); err == nil || !strings.Contains(err.Error(), "focus events exceeded") {
		t.Fatalf("expected bounded focus loop, got %v", err)
	}
	if want := []string{"a", "b", "a", "b", "a", "b", "a", "b"}; !slices.Equal(calls, want) || r.Focus != "a" {
		t.Fatalf("calls=%v focus=%s", calls, r.Focus)
	}
	if err := r.FlushFocusEvents(); err != nil || len(calls) != maxFocusTransitions {
		t.Fatalf("unstable tracker after limit: calls=%v err=%v", calls, err)
	}
}

func TestFocusLifecycleBatchPublishesFinalScopeAndDropsStalePaste(t *testing.T) {
	var calls []string
	log := func(id string) func() { return func() { calls = append(calls, id) } }
	r, err := LoadNode(widgets.Box(
		widgets.Input("").SetID("base"),
		widgets.Modal("m1", "M1", widgets.Input("").SetID("first"),
			widgets.Input("").SetID("preferred").AutoFocus().OnFocusDo(log("m1"))).
			Layer(core.LayerDialog).Hidden(true),
		widgets.Modal("m2", "M2", widgets.Input("").SetID("top").AutoFocus().OnFocusDo(log("m2"))).
			Layer(core.LayerDialog).ZIndex(1).Hidden(true)),
		nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Batch(func() error {
		if err := r.Patch("m1", map[string]any{"hidden": false}); err != nil {
			return err
		}
		if err := r.Patch("m2", map[string]any{"hidden": false}); err != nil {
			return err
		}
		return r.Patch("m2", map[string]any{"hidden": true})
	}); err != nil {
		t.Fatal(err)
	}
	if r.Focus != "preferred" || !slices.Equal(calls, []string{"m1"}) {
		t.Fatalf("intermediate scope published: focus=%q events=%v", r.Focus, calls)
	}
	if err := r.Patch("m2", map[string]any{"hidden": false}); err != nil {
		t.Fatal(err)
	}
	gen, target, modal := r.Generation(), r.Focus, r.ActiveModalID()
	if err := r.Key(tcell.NewEventKey(tcell.KeyEscape, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if applied, err := r.ApplyGuardedPaste(gen, target, modal, "stale"); applied || err != nil ||
		r.Focus != "preferred" || r.State["preferred"].Value != "" {
		t.Fatalf("stale paste: applied=%v err=%v focus=%q", applied, err, r.Focus)
	}
	if !slices.Equal(calls, []string{"m1", "m2", "m1"}) {
		t.Fatalf("focus lifecycle=%v", calls)
	}
}

func TestLuaFocusLifecycleRespectsEpochAndDispatchesUnmountedBlur(t *testing.T) {
	r, err := Load(`
local ui = require("ui")
return {
  view = ui.column {
    ui.button { id = "a", text = "A", on_focus = "focus", on_blur = "blur" },
    ui.button { id = "b", text = "B", auto_focus = true, on_focus = "focus", on_blur = "blur" },
  },
  actions = {
    focus = function(e) ui.set("log", (ui.get("log") or "") .. "+" .. e.id) end,
    blur = function(e) ui.set("log", (ui.get("log") or "") .. "-" .. e.id) end,
    noop = function() end,
    remount = function()
      ui.replace("b", ui.input { id = "b", auto_focus = true, on_focus = "focus", on_blur = "blur" })
    end,
  },
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Action("noop", nil); err != nil {
		t.Fatal(err)
	}
	if r.Focus != "b" || r.String("log", "") != "+b" {
		t.Fatalf("initial autofocus: focus=%q log=%q", r.Focus, r.String("log", ""))
	}
	if err := r.Patch("b", map[string]any{"text": "B updated"}); err != nil {
		t.Fatal(err)
	}
	if err := r.Action("remount", nil); err != nil {
		t.Fatal(err)
	}
	if r.Focus != "b" || r.String("log", "") != "+b-b+b" {
		t.Fatalf("type-change epoch: focus=%q log=%q", r.Focus, r.String("log", ""))
	}
}

func TestFocusLifecycleDispatchesRemovedInlineBlurAfterCommit(t *testing.T) {
	var calls []string
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		if rt.Bool("replacement", false) {
			return widgets.Column(widgets.Button("B").SetID("b").OnFocusDo(func() {
				calls = append(calls, "focus:b")
			}))
		}
		return widgets.Column(widgets.Button("A").SetID("a").OnBlurDo(func() {
			if rt.Nodes["a"] != nil || !rt.Bool("replacement", false) {
				t.Error("blur ran before the replacement committed")
			}
			calls = append(calls, "blur:a")
		}))
	}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.FlushFocusEvents(); err != nil {
		t.Fatal(err)
	}
	abort := errors.New("abort")
	if err := r.Batch(func() error {
		if err := r.Set("replacement", true); err != nil {
			return err
		}
		return abort
	}); !errors.Is(err, abort) || len(calls) != 0 {
		t.Fatalf("rolled-back batch: err=%v callbacks=%v", err, calls)
	}
	if err := r.Batch(func() error { return r.Set("replacement", true) }); err != nil {
		t.Fatal(err)
	}
	s := newScreenSpy(t, 30, 12)
	for range 10 {
		r.Draw(s, "")
	}
	if !slices.Equal(calls, []string{"blur:a", "focus:b"}) {
		t.Fatalf("callbacks from unmounted inline actions: %v", calls)
	}
}
