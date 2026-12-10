package runtime

import (
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestAnchorLayoutRejectsInvalidGraphDefensively(t *testing.T) {
	r, err := LoadNode(widgets.Box(
		widgets.Button("base").SetID("base"),
		widgets.Button("popup").SetID("popup").AnchorTo("base", "below"),
	), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.Nodes["popup"].Props["anchor"] = map[string]any{"target": "popup"}
	if err := r.Layout(20, 8); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.DevDiagnostic(), "cycle") || !widgets.Hidden(r.Nodes["popup"]) || r.Focus == "popup" {
		t.Fatalf("invalid graph: diagnostic=%q, focus=%q", r.DevDiagnostic(), r.Focus)
	}
}

func TestCustomCursorAnchorAllowsOneExtraLayoutPass(t *testing.T) {
	clock := core.NewVirtualClock(time.Time{})
	start := clock.Now()
	paints := 0
	r, err := LoadNode(widgets.Box(
		widgets.Custom(func(c terminal.Canvas) {
			paints++
			x := 2
			if clock.Now().After(start) {
				x = 4
			}
			c.(terminal.CursorCanvas).SetCursor(x, 0)
		}).SetID("custom").Absolute(1, 1).Size(8, 1),
		widgets.Text("tip").SetID("tip").AnchorTo("custom", core.AnchorCursor),
	), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.SetClock(clock)
	screen := newScreenSpy(t, 20, 8)
	r.Draw(screen, "")
	if got := r.Nodes["tip"].Rect; paints != 2 || got.X != 3 || got.Y != 2 {
		t.Fatalf("first paint: count=%d, anchor=%+v", paints, got)
	}
	clock.Advance(time.Millisecond)
	r.Draw(screen, "")
	if got := r.Nodes["tip"].Rect; paints != 4 || got.X != 5 || got.Y != 2 {
		t.Fatalf("moved cursor: count=%d, anchor=%+v", paints, got)
	}
	r.Draw(screen, "")
	if paints != 5 {
		t.Fatalf("stable cursor painted %d times, want 5", paints)
	}
}
func TestAnchorGraphRejectsCyclesAndChainsAtCommit(t *testing.T) {
	r, err := LoadNode(widgets.Box(
		widgets.Text("target").SetID("target").Absolute(1, 1),
		widgets.Box(widgets.Text("child").SetID("child")).SetID("popup").AnchorTo("target", "below"),
		widgets.Text("other").SetID("other"),
	), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for _, spec := range []struct{ sender, target string }{
		{"popup", "popup"}, {"popup", "child"}, {"target", "popup"}, {"other", "child"},
	} {
		rev, root := r.Revision, r.Root
		err := r.Batch(func() error {
			if err := r.Set("invalid", true); err != nil {
				return err
			}
			return r.Patch(spec.sender, map[string]any{"anchor": map[string]any{"target": spec.target}})
		})
		if err == nil || !strings.Contains(err.Error(), "anchor") || r.Revision != rev || r.Root != root || r.Bool("invalid") {
			t.Fatalf("%s→%s did not roll back: %v", spec.sender, spec.target, err)
		}
	}
}

func TestHiddenAndRemovedTargetsDisableAnchoredModal(t *testing.T) {
	r, err := LoadNode(widgets.Column(
		widgets.Button("base").SetID("base"),
		widgets.Box(widgets.Text("trigger").SetID("trigger").Height(1)).SetID("container"),
		widgets.Modal("dialog", "", widgets.Button("ok").SetID("ok")).Size(10, 4).AnchorTo("trigger", "below"),
	), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(24, 10); err != nil {
		t.Fatal(err)
	}
	assertScope := func(modal, focus string) {
		t.Helper()
		if r.ActiveModalID() != modal || r.Focus != focus {
			t.Fatalf("modal=%q focus=%q, want %q/%q", r.ActiveModalID(), r.Focus, modal, focus)
		}
	}
	assertScope("dialog", "ok")
	if err := r.Patch("container", map[string]any{"hidden": true}); err != nil {
		t.Fatal(err)
	}
	assertScope("", "base")
	if err := r.Patch("container", map[string]any{"hidden": false}); err != nil {
		t.Fatal(err)
	}
	assertScope("dialog", "ok")
	if err := r.Replace("container", widgets.Box(widgets.Text("replacement"))); err != nil {
		t.Fatal(err)
	}
	assertScope("", "base")
}

func TestAnchorStrictLuaFocusValidatesAgainstStagedScroll(t *testing.T) {
	r, err := Load(`
return { view=ui.column{
  ui.scroll{id='sc',height=2,ui.text{id='target',text='target',height=1},ui.text{text='tail',height=20}},
  ui.button{id='popup',text='popup',width=7,height=1,anchor={target='target'}},
}, actions={
  attempt=function()
    ui.set('changed', true)
    ui.scroll_to_bottom('sc')
    ui.focus('popup')
  end,
} }`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(20, 8); err != nil {
		t.Fatal(err)
	}
	rev := r.Revision
	if err := r.Action("attempt", nil); err == nil || !strings.Contains(err.Error(), "ui.focus") {
		t.Fatalf("focus into clipped anchor: %v", err)
	}
	if r.Bool("changed") || r.Revision != rev || r.State["sc"].Scroll != 0 || widgets.Hidden(r.Nodes["popup"]) {
		t.Fatalf("rollback leaked model, layout or scroll: rev=%d scroll=%d", r.Revision, r.State["sc"].Scroll)
	}
}

func TestCursorAnchorTracksEditorBeforePaint(t *testing.T) {
	r, err := LoadNode(widgets.Box(
		widgets.Input("").SetID("editor").Absolute(2, 1).Size(8, 1),
		widgets.Text("tip").SetID("tip").Size(3, 1).AnchorTo("editor", core.AnchorCursor),
	), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(20, 8); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyRune, 'x', 0)); err != nil {
		t.Fatal(err)
	}
	if got := r.Nodes["tip"].Rect; got.X != 3 || got.Y != 2 {
		t.Fatalf("logical cursor not reflected before paint: %+v", got)
	}
}

func TestDrawChangesAnchorFocusWithoutPublishingLifecycle(t *testing.T) {
	calls := 0
	r, err := LoadNode(widgets.Box(
		widgets.Button("base").SetID("base"),
		widgets.Button("target").SetID("target").Absolute(0, 4),
		widgets.Button("popup").SetID("popup").AnchorTo("target", "right").OnBlurDo(func() { calls++ }),
	), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(20, 8); err != nil {
		t.Fatal(err)
	}
	if err := r.SetFocus("popup"); err != nil {
		t.Fatal(err)
	}
	r.Draw(newScreenSpy(t, 20, 3), "")
	if err := r.FlushFocusEvents(); err != nil {
		t.Fatal(err)
	}
	if r.Focus == "popup" || calls != 0 {
		t.Fatalf("draw retained invalid focus or emitted blur: focus=%q blur=%d", r.Focus, calls)
	}
}
