package input

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/render"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

type spyClipboard struct {
	writes []string
	text   string
}

func (c *spyClipboard) Read() (string, error) {
	return c.text, nil
}

func (c *spyClipboard) Write(text string) error {
	c.writes = append(c.writes, text)
	c.text = text
	return nil
}

func TestSelectableTextDragCopyEscStaleRevisionAndClip(t *testing.T) {
	cb := &spyClipboard{}
	selTxt := widgets.Text("Привет 🌍мир!").SetID("txt").Selectable(true)
	selTxt.Rect = core.Rect{X: 2, Y: 1, W: 16, H: 1}
	selTxt.Clip = core.Rect{X: 2, Y: 1, W: 16, H: 1}

	plainTxt := widgets.Text("NonSelectable").SetID("plain")
	plainTxt.Rect = core.Rect{X: 2, Y: 2, W: 16, H: 1}
	plainTxt.Clip = core.Rect{X: 2, Y: 2, W: 16, H: 1}

	root := widgets.Column(selTxt, plainTxt).SetID("root")
	root.Rect = core.Rect{X: 0, Y: 0, W: 24, H: 6}
	root.Clip = core.Rect{X: 0, Y: 0, W: 24, H: 6}

	st := &State{}
	ctx := &widgets.Context{
		Root:      root,
		Nodes:     map[string]*widgets.Node{"root": root, "txt": selTxt, "plain": plainTxt},
		State:     map[string]*state.WidgetState{},
		Clipboard: cb,
		Revision:  10,
	}

	if err := HandleMouse(ctx, st, tcell.NewEventMouse(2, 2, tcell.ButtonPrimary, 0)); err != nil {
		t.Fatal(err)
	}
	if err := HandleMouse(ctx, st, tcell.NewEventMouse(2, 2, tcell.ButtonNone, 0)); err != nil {
		t.Fatal(err)
	}
	if ctx.Selection.Active {
		t.Fatalf("non-selectable text must not start selection: %+v", ctx.Selection)
	}

	if err := HandleMouse(ctx, st, tcell.NewEventMouse(4, 1, tcell.ButtonPrimary, 0)); err != nil {
		t.Fatal(err)
	}
	if !st.Selecting || !ctx.Selection.Active {
		t.Fatalf("expected active selection on press")
	}
	if err := HandleMouse(ctx, st, tcell.NewEventMouse(11, 1, tcell.ButtonPrimary, 0)); err != nil {
		t.Fatal(err)
	}
	if err := HandleMouse(ctx, st, tcell.NewEventMouse(11, 1, tcell.ButtonNone, 0)); err != nil {
		t.Fatal(err)
	}
	if st.Selecting {
		t.Fatalf("expected Selecting cleared on release")
	}
	if len(cb.writes) != 0 {
		t.Fatalf("expected no clipboard write without copy_on_select, got %v", cb.writes)
	}

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(24, 6)
	renderCtx := *ctx
	renderCtx.Theme = core.DefaultTheme()
	var buf render.CellBuffer
	render.Draw(&renderCtx, &buf, sim, 24, 6, "")
	sim.Show()

	if err := HandleKey(ctx, Options{Focus: st}, tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	if len(cb.writes) != 1 || cb.writes[0] != "ивет 🌍" {
		t.Fatalf("expected Ctrl+C copy %q, got %v", "ивет 🌍", cb.writes)
	}

	if err := HandleKey(ctx, Options{Focus: st}, tcell.NewEventKey(tcell.KeyEscape, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if ctx.Selection.Active {
		t.Fatalf("expected Esc to clear selection, got %+v", ctx.Selection)
	}

	selTxt.CopyOnSelect(true)
	if err := HandleMouse(ctx, st, tcell.NewEventMouse(2, 1, tcell.ButtonPrimary, 0)); err != nil {
		t.Fatal(err)
	}
	if err := HandleMouse(ctx, st, tcell.NewEventMouse(8, 1, tcell.ButtonPrimary, 0)); err != nil {
		t.Fatal(err)
	}
	if err := HandleMouse(ctx, st, tcell.NewEventMouse(8, 1, tcell.ButtonNone, 0)); err != nil {
		t.Fatal(err)
	}
	if len(cb.writes) != 2 || cb.writes[1] != "Привет" {
		t.Fatalf("expected copy_on_select copy %q, got %v", "Привет", cb.writes)
	}

	ctx.Revision = 11
	if err := HandleKey(ctx, Options{Focus: st}, tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	if ctx.Selection.Active || len(cb.writes) != 2 {
		t.Fatalf("expected stale revision selection cleared without copy, active=%v writes=%v", ctx.Selection.Active, cb.writes)
	}
}

func TestSelectionModalScopeSwitchAndPasswordCopyRefusal(t *testing.T) {
	cb := &spyClipboard{}
	selTxt := widgets.Text("VisibleCopy").SetID("txt").Selectable(true).CopyOnSelect(true)
	selTxt.Rect = core.Rect{X: 0, Y: 0, W: 14, H: 1}
	selTxt.Clip = core.Rect{X: 0, Y: 0, W: 14, H: 1}

	pw := widgets.Input("secret-token").SetID("pw").Echo("password")
	pw.Rect = core.Rect{X: 0, Y: 1, W: 14, H: 1}
	pw.Clip = core.Rect{X: 0, Y: 1, W: 14, H: 1}

	hiddenEcho := widgets.Input("pin-999").SetID("pin").Echo("none")
	hiddenEcho.Rect = core.Rect{X: 0, Y: 2, W: 14, H: 1}
	hiddenEcho.Clip = core.Rect{X: 0, Y: 2, W: 14, H: 1}

	modal := widgets.Modal("m", "Auth").Prop("hidden", true)
	modal.Rect = core.Rect{X: 0, Y: 0, W: 14, H: 3}
	modal.Clip = core.Rect{X: 0, Y: 0, W: 14, H: 3}

	root := widgets.Column(selTxt, pw, hiddenEcho, modal).SetID("root")
	root.Rect = core.Rect{X: 0, Y: 0, W: 20, H: 6}
	root.Clip = core.Rect{X: 0, Y: 0, W: 20, H: 6}

	st := &State{}
	ctx := &widgets.Context{
		Root: root,
		Nodes: map[string]*widgets.Node{
			"root": root,
			"txt":  selTxt,
			"pw":   pw,
			"pin":  hiddenEcho,
			"m":    modal,
		},
		State: map[string]*state.WidgetState{
			"pw":  {Value: "secret-token", Anchor: 0, Cursor: 6},
			"pin": {Value: "pin-999", Anchor: 0, Cursor: 7},
		},
		Clipboard: cb,
		Capabilities: terminal.CapabilityProfile{
			Known:  true,
			Colors: 256,
		},
		Revision: 1,
	}

	ctx.Focus = "pw"
	if err := HandleKey(ctx, Options{Focus: st}, tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	if err := HandleKey(ctx, Options{Focus: st}, tcell.NewEventKey(tcell.KeyCtrlX, 0, tcell.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	ctx.Focus = "pin"
	if err := HandleKey(ctx, Options{Focus: st}, tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	if len(cb.writes) != 0 {
		t.Fatalf("password/none input must never copy to clipboard, got %v", cb.writes)
	}

	if err := HandleMouse(ctx, st, tcell.NewEventMouse(0, 0, tcell.ButtonPrimary, 0)); err != nil {
		t.Fatal(err)
	}
	if err := HandleMouse(ctx, st, tcell.NewEventMouse(5, 0, tcell.ButtonPrimary, 0)); err != nil {
		t.Fatal(err)
	}
	if !ctx.Selection.Active {
		t.Fatalf("expected active selection")
	}

	modal.Prop("hidden", false)
	ReconcileFocus(ctx, st)
	if ctx.Selection.Active || st.Selecting {
		t.Fatalf("expected selection cleared on modal scope switch")
	}
}
