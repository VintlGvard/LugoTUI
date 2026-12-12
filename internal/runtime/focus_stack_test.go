package runtime

import (
	"errors"
	"strconv"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestFocusScopeRestoresBeyondInlineCapacity(t *testing.T) {
	root := widgets.Column().SetID("root")
	for i := range 24 {
		root.Add(widgets.Input("").SetID("field" + strconv.Itoa(i)))
	}
	root.Add(widgets.Modal("dialog", "", widgets.Button("ok").SetID("ok")).Hidden(true))
	r, err := LoadNode(root, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.SetFocus("field20"); err != nil {
		t.Fatal(err)
	}
	r.ReconcileFocus()
	if err := r.Patch("dialog", map[string]any{"hidden": false}); err != nil || r.Focus != "ok" {
		t.Fatalf("opening dialog: focus=%q err=%v", r.Focus, err)
	}
	if err := r.Patch("field20", map[string]any{"disabled": true}); err != nil {
		t.Fatal(err)
	}
	if err := r.Patch("dialog", map[string]any{"hidden": true}); err != nil || r.Focus != "field21" {
		t.Fatalf("closing dialog: focus=%q err=%v", r.Focus, err)
	}
}

func TestFocusScopeStackNestedCloseAndRemovedTargetFallback(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		baseChildren := []*widgets.Node{
			widgets.Input("").SetID("b0"),
		}
		if !rt.Bool("drop_b1") {
			baseChildren = append(baseChildren, widgets.Input("").SetID("b1"))
		}
		baseChildren = append(baseChildren, widgets.Input("").SetID("b2"))

		rootChildren := []*widgets.Node{
			widgets.Column(baseChildren...).SetID("base_col"),
		}
		if rt.Bool("m1") {
			m1Children := []*widgets.Node{
				widgets.Input("").SetID("m1_a"),
				widgets.Input("").SetID("m1_b"),
			}
			if rt.Bool("m2") {
				m1Children = append(m1Children,
					widgets.Modal("m2", "M2",
						widgets.Input("").SetID("m2_a"),
						widgets.Input("").SetID("m2_b"),
					).Layer(core.LayerDialog).ZIndex(10),
				)
			}
			rootChildren = append(rootChildren,
				widgets.Modal("m1", "M1", m1Children...).Layer(core.LayerDialog).ZIndex(1),
			)
		}
		return widgets.Box(rootChildren...).SetID("root")
	}, map[string]any{"m1": false, "m2": false, "drop_b1": false}, map[string]GoActionFunc{
		"open_m1": func(rt *Runtime, _ map[string]any) error { return rt.Set("m1", true) },
		"open_m2": func(rt *Runtime, _ map[string]any) error { return rt.Set("m2", true) },
		"close_m1_and_drop_b1": func(rt *Runtime, _ map[string]any) error {
			return rt.Batch(func() error {
				if err := rt.Set("drop_b1", true); err != nil {
					return err
				}
				return rt.Set("m1", false)
			})
		},
		"fail_open_m1": func(rt *Runtime, _ map[string]any) error {
			if err := rt.Set("m1", true); err != nil {
				return err
			}
			return errors.New("rollback focus stack")
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.SetFocus("b1"); err != nil {
		t.Fatal(err)
	}
	if err := r.Action("fail_open_m1", nil); err == nil {
		t.Fatal("expected fail_open_m1 error")
	}
	if r.Focus != "b1" || len(r.focusStack) != 1 || r.focusStack[0].ScopeID != "" {
		t.Fatalf("failed action leaked focusStack: focus=%q stack=%+v", r.Focus, r.focusStack)
	}

	if err := r.Action("open_m1", nil); err != nil {
		t.Fatal(err)
	}
	if err := r.SetFocus("m1_b"); err != nil {
		t.Fatal(err)
	}
	if err := r.Action("open_m2", nil); err != nil {
		t.Fatal(err)
	}
	if r.Focus != "m2_a" || len(r.focusStack) != 3 {
		t.Fatalf("expected M2 active with stack len 3, got focus=%q stack=%+v", r.Focus, r.focusStack)
	}

	if err := r.Action("close_m1_and_drop_b1", nil); err != nil {
		t.Fatal(err)
	}
	if r.Focus != "b2" {
		t.Fatalf("expected nearest preorder fallback b2 after b1 removal, got %q", r.Focus)
	}
	if len(r.focusStack) != 1 || r.focusStack[0].ScopeID != "" {
		t.Fatalf("expected only root frame after closing M1+nested M2, got %+v", r.focusStack)
	}

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(40, 12)
	beforeFocus := r.Focus
	beforeStackLen := len(r.focusStack)
	r.Draw(sim, "")
	if r.Focus != beforeFocus || len(r.focusStack) != beforeStackLen {
		t.Fatalf("Draw mutated focus: before=%q/%d after=%q/%d", beforeFocus, beforeStackLen, r.Focus, len(r.focusStack))
	}
}

func TestFocusScopeStackZReorderBatchTransientModalAndReopenReset(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		children := []*widgets.Node{
			widgets.Input("").SetID("base_a"),
			widgets.Input("").SetID("base_b"),
		}
		if rt.Bool("m1") {
			children = append(children,
				widgets.Modal("m1", "M1",
					widgets.Input("").SetID("m1_a"),
					widgets.Input("").SetID("m1_b"),
				).Layer(core.LayerDialog).ZIndex(rt.Int("z1", 1)),
			)
		}
		if rt.Bool("m2") {
			children = append(children,
				widgets.Modal("m2", "M2",
					widgets.Input("").SetID("m2_a"),
					widgets.Input("").SetID("m2_b"),
				).Layer(core.LayerDialog).ZIndex(rt.Int("z2", 2)),
			)
		}
		return widgets.Box(children...).SetID("root")
	}, map[string]any{"m1": false, "m2": false, "z1": 1, "z2": 2}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.SetFocus("base_b"); err != nil {
		t.Fatal(err)
	}

	if err := r.Batch(func() error {
		if err := r.Set("m1", true); err != nil {
			return err
		}
		if err := r.Set("m2", true); err != nil {
			return err
		}
		return r.Set("m2", false)
	}); err != nil {
		t.Fatal(err)
	}
	if r.Focus != "m1_a" || len(r.focusStack) != 2 || r.focusStack[1].ScopeID != "m1" {
		t.Fatalf("Batch transient M2 leaked into focusStack: focus=%q stack=%+v", r.Focus, r.focusStack)
	}

	if err := r.SetFocus("m1_b"); err != nil {
		t.Fatal(err)
	}
	if err := r.Set("m2", true); err != nil {
		t.Fatal(err)
	}
	if r.Focus != "m2_a" {
		t.Fatalf("expected m2_a on M2 open, got %q", r.Focus)
	}
	if err := r.SetFocus("m2_b"); err != nil {
		t.Fatal(err)
	}

	if err := r.Set("z1", 10); err != nil {
		t.Fatal(err)
	}
	if r.Focus != "m1_b" {
		t.Fatalf("expected M1 LastFocus m1_b after raising M1 above M2, got %q", r.Focus)
	}

	if err := r.Set("z1", 1); err != nil {
		t.Fatal(err)
	}
	if r.Focus != "m2_b" {
		t.Fatalf("expected M2 LastFocus m2_b after lowering M1 below M2, got %q", r.Focus)
	}

	if err := r.Set("m2", false); err != nil {
		t.Fatal(err)
	}
	if r.Focus != "m1_b" {
		t.Fatalf("expected M1 LastFocus m1_b after M2 close, got %q", r.Focus)
	}

	if err := r.Set("m2", true); err != nil {
		t.Fatal(err)
	}
	if r.Focus != "m2_a" {
		t.Fatalf("re-opened modal must not retain closed frame focus, got %q want m2_a", r.Focus)
	}

	if err := r.Batch(func() error {
		if err := r.Set("m2", false); err != nil {
			return err
		}
		return r.Set("m1", false)
	}); err != nil {
		t.Fatal(err)
	}
	if r.Focus != "base_b" {
		t.Fatalf("expected base_b restored after closing M2+M1, got %q", r.Focus)
	}
}
