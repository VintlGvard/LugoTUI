package tui_test

import (
	"errors"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestRuntimeBatchPublicAPI(t *testing.T) {
	viewCalls := 0
	var inRenderBatchErr error
	triggerInRender := false
	rt, err := tui.LoadViewFunc(
		func(r *tui.Runtime) *tui.Node {
			viewCalls++
			if triggerInRender {
				inRenderBatchErr = r.Batch(func() error { return r.Set("x", 99) })
			}
			return tui.Column(
				tui.Input("").SetID("a").Bind("a"),
				tui.Input("").SetID("b").Bind("b"),
			).SetID("root")
		},
		tui.WithState("a", "one"),
		tui.WithState("b", "two"),
		tui.WithAction("apply", func(r *tui.Runtime, _ any) error {
			return r.Batch(func() error {
				if err := r.Set("a", "alpha"); err != nil {
					return err
				}
				return r.Set("b", "beta")
			})
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	viewCalls = 0
	revBefore := rt.Revision()
	if err := rt.Batch(func() error {
		if err := rt.Set("a", "first"); err != nil {
			return err
		}
		if err := rt.Set("b", "second"); err != nil {
			return err
		}
		return rt.SetFocus("b")
	}); err != nil {
		t.Fatalf("Batch failed: %v", err)
	}
	if viewCalls != 1 || rt.Revision() != revBefore+1 || rt.Focus() != "b" {
		t.Fatalf("unexpected Batch state: views=%d rev=%d/%d focus=%q", viewCalls, rt.Revision(), revBefore+1, rt.Focus())
	}

	viewCalls = 0
	revBefore = rt.Revision()
	if err := rt.Action("apply", nil); err != nil {
		t.Fatalf("Action with nested Batch failed: %v", err)
	}
	if viewCalls != 1 || rt.Revision() != revBefore+1 || rt.String("a") != "alpha" || rt.String("b") != "beta" {
		t.Fatalf("unexpected Action+Batch state: views=%d rev=%d/%d a=%q b=%q", viewCalls, rt.Revision(), revBefore+1, rt.String("a"), rt.String("b"))
	}

	triggerInRender = true
	if err := rt.Set("a", "trigger"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	if !errors.Is(inRenderBatchErr, tui.ErrMutationDuringRender) {
		t.Fatalf("expected ErrMutationDuringRender for Batch inside ViewFunc, got %v", inRenderBatchErr)
	}
}
