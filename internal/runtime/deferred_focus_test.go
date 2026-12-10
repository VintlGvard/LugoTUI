package runtime

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestDeferredFocusNewNodeInViewFuncActionAndBatch(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		children := []*widgets.Node{
			widgets.Input("").SetID("base_a"),
			widgets.Input("").SetID("base_b"),
		}
		if rt.Bool("open") {
			children = append(children,
				widgets.Overlay(
					widgets.Column(
						widgets.Input("").SetID("dlg_first"),
						widgets.Input("").SetID("dlg_target"),
					).SetID("dlg_col"),
				).SetID("dlg").Prop("modal", true),
			)
		}
		return widgets.Column(children...).SetID("root")
	}, map[string]any{"open": false}, map[string]GoActionFunc{
		"open_and_focus": func(rt *Runtime, _ map[string]any) error {
			if err := rt.Set("open", true); err != nil {
				return err
			}
			return rt.SetFocus("dlg_target")
		},
		"focus_before_set": func(rt *Runtime, _ map[string]any) error {
			if err := rt.SetFocus("dlg_target"); err != nil {
				return err
			}
			return rt.Set("open", true)
		},
		"close": func(rt *Runtime, _ map[string]any) error {
			return rt.Set("open", false)
		},
		"focus_base_while_modal": func(rt *Runtime, _ map[string]any) error {
			return rt.SetFocus("base_b")
		},
		"open_with_missing_focus": func(rt *Runtime, _ map[string]any) error {
			if err := rt.Set("open", true); err != nil {
				return err
			}
			return rt.SetFocus("does_not_exist")
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.SetFocus("base_a"); err != nil {
		t.Fatal(err)
	}

	if err := r.Action("open_and_focus", nil); err != nil {
		t.Fatalf("open_and_focus failed: %v", err)
	}
	if r.Focus != "dlg_target" {
		t.Fatalf("Focus = %q, want dlg_target", r.Focus)
	}

	if err := r.Action("focus_base_while_modal", nil); err != nil {
		t.Fatalf("focus_base_while_modal failed: %v", err)
	}
	if r.Focus != "dlg_target" {
		t.Fatalf("Focus should stay in modal, got %q", r.Focus)
	}
	if err := r.Action("close", nil); err != nil {
		t.Fatalf("close failed: %v", err)
	}
	if r.Focus != "base_b" {
		t.Fatalf("after modal close Focus = %q, want base_b", r.Focus)
	}

	if err := r.Action("focus_before_set", nil); err != nil {
		t.Fatalf("focus_before_set failed: %v", err)
	}
	if r.Focus != "dlg_target" {
		t.Fatalf("Focus after focus_before_set = %q, want dlg_target", r.Focus)
	}
	if err := r.Action("close", nil); err != nil {
		t.Fatal(err)
	}

	if err := r.Batch(func() error {
		if err := r.Set("open", true); err != nil {
			return err
		}
		return r.SetFocus("dlg_target")
	}); err != nil {
		t.Fatalf("Batch open+focus failed: %v", err)
	}
	if r.Focus != "dlg_target" {
		t.Fatalf("Focus after Batch = %q, want dlg_target", r.Focus)
	}
	if err := r.Action("close", nil); err != nil {
		t.Fatal(err)
	}

	revBefore := r.Revision
	err = r.Action("open_with_missing_focus", nil)
	if err == nil || !strings.Contains(err.Error(), "action committed; focus:") {
		t.Fatalf("expected C2 'action committed; focus:' error, got %v", err)
	}
	if !r.Bool("open") || r.Revision != revBefore+1 {
		t.Fatalf("C2 contract violated: expected model committed (open=%v rev=%d/%d)", r.Bool("open"), r.Revision, revBefore+1)
	}
	if r.Focus != "dlg_first" {
		t.Fatalf("expected reconciled fallback focus dlg_first, got %q", r.Focus)
	}
}

func TestDeferredFocusHiddenToggleModalAndOutsideModalOutsideTxn(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		return widgets.Column(
			widgets.Input("").SetID("base_a"),
			widgets.Input("").SetID("base_b"),
			widgets.Overlay(
				widgets.Input("").SetID("modal_in"),
			).SetID("modal").Prop("modal", true).Prop("hidden", !rt.Bool("open")),
		).SetID("root")
	}, map[string]any{"open": false}, map[string]GoActionFunc{
		"open": func(rt *Runtime, _ map[string]any) error {
			if err := rt.Set("open", true); err != nil {
				return err
			}
			return rt.SetFocus("modal_in")
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.Action("open", nil); err != nil {
		t.Fatalf("open hidden-toggled modal failed: %v", err)
	}
	if r.Focus != "modal_in" {
		t.Fatalf("Focus = %q, want modal_in", r.Focus)
	}

	if err := r.SetFocus("base_b"); err == nil || !strings.Contains(err.Error(), "outside active modal") {
		t.Fatalf("expected outside active modal error outside transaction, got %v", err)
	}
}

func TestDeferredFocusLuaModalOpenAndReturn(t *testing.T) {
	const src = `
local ui = require("ui")
return {
	view = ui.column {
		id = "root",
		ui.input { id = "base_a" },
		ui.input { id = "base_b" },
		ui.overlay {
			id = "dlg",
			modal = true,
			hidden = true,
			ui.input { id = "dlg_first" },
			ui.input { id = "dlg_target" },
		},
	},
	actions = {
		open = function()
			ui.patch("dlg", { hidden = false })
			ui.focus("dlg_target")
		end,
		set_return = function()
			ui.focus("base_b")
		end,
		close = function()
			ui.patch("dlg", { hidden = true })
		end,
	},
}
`
	r, err := Load(src)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.Action("open", nil); err != nil {
		t.Fatalf("Lua open failed: %v", err)
	}
	if r.Focus != "dlg_target" {
		t.Fatalf("Lua Focus = %q, want dlg_target", r.Focus)
	}
	if err := r.Action("set_return", nil); err != nil {
		t.Fatalf("Lua set_return failed: %v", err)
	}
	if r.Focus != "dlg_target" {
		t.Fatalf("Lua Focus should stay in modal, got %q", r.Focus)
	}
	if err := r.Action("close", nil); err != nil {
		t.Fatalf("Lua close failed: %v", err)
	}
	if r.Focus != "base_b" {
		t.Fatalf("Lua Focus after close = %q, want base_b", r.Focus)
	}
}
