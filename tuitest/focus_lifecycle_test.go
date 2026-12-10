package tuitest

import (
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotFocusLifecycleAfterCommit(t *testing.T) {
	var mu sync.Mutex
	var events []string
	abort := errors.New("abort")
	p := New(t, WithViewFunc(func(rt *tui.Runtime) *tui.Node {
		button := func(id string) *tui.Node {
			return tui.Button(id).SetID(id).Prop("on_focus", "focus").Prop("on_blur", "blur")
		}
		return tui.Column(
			button("a"),
			button("b"),
			tui.Modal("dialog", "Focus", button("first"), button("preferred").Prop("auto_focus", true)).
				Layer(tui.LayerDialog).Hidden(!rt.Bool("open")).OnCloseErr(func() error { return rt.Set("open", false) }),
		)
	}),
		WithAction("focus", func(_ *tui.Runtime, event any) error {
			mu.Lock()
			defer mu.Unlock()
			events = append(events, "focus:"+event.(map[string]any)["id"].(string))
			return nil
		}),
		WithAction("blur", func(_ *tui.Runtime, event any) error {
			mu.Lock()
			defer mu.Unlock()
			events = append(events, "blur:"+event.(map[string]any)["id"].(string))
			return nil
		}),
		WithAction("rollback", func(rt *tui.Runtime, _ any) error {
			return rt.Batch(func() error {
				if err := rt.Set("open", true); err != nil {
					return err
				}
				if err := rt.SetFocus("preferred"); err != nil {
					return err
				}
				return abort
			})
		}),
	)
	p.Press("tab")
	p.Click("a")
	if err := p.Program().Send("rollback", nil); !errors.Is(err, abort) {
		t.Fatalf("rollback: %v", err)
	}
	p.Drain()
	p.AssertFocus("a")
	if err := p.Program().Set("open", true); err != nil {
		t.Fatal(err)
	}
	p.Drain()
	p.AssertFocus("preferred")
	p.Press("tab")
	p.AssertFocus("first")
	for range 10 {
		p.Resize(80, 24)
	}
	p.FocusWindow(false)
	p.Press("esc")
	p.AssertFocus("a")
	if err := p.Program().Set("open", true); err != nil {
		t.Fatal(err)
	}
	p.Drain()
	p.AssertFocus("preferred")
	mu.Lock()
	defer mu.Unlock()
	want := []string{"focus:a", "blur:a", "focus:b", "blur:b", "focus:a", "blur:a", "focus:preferred",
		"blur:preferred", "focus:first", "blur:first", "focus:a", "blur:a", "focus:preferred"}
	if !slices.Equal(events, want) {
		t.Fatalf("focus events = %v, want %v", events, want)
	}
}
