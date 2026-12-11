package runtime

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/render"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

type devTools struct {
	toggle     terminal.KeySpec
	open       bool
	mouseLatch bool
}

func (r *Runtime) EnableDevTools(toggle terminal.KeySpec) {
	r.devTools = &devTools{toggle: toggle}
}

func (r *Runtime) TakeDevTools(previous *Runtime) {
	r.devTools, previous.devTools = previous.devTools, nil
}

func (r *Runtime) DevToolsOpen() bool {
	return r != nil && r.devTools != nil && r.devTools.open
}

func (d *devTools) show() { d.open = true }

func (d *devTools) key(e *tcell.EventKey) {
	if e != nil && (e.Key() == tcell.KeyEscape || d.toggle.Matches(e)) {
		d.open = false
	}
}

func (r *Runtime) BlockDevToolsMouse(e *tcell.EventMouse) bool {
	d := r.devTools
	if d == nil || !d.open && !d.mouseLatch {
		return false
	}
	d.mouseLatch = e.Buttons()&^(tcell.WheelUp|tcell.WheelDown|tcell.WheelLeft|tcell.WheelRight) != 0
	return true
}

func (r *Runtime) drawDevTools(cb *render.CellBuffer, w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	panel := core.Rect{Y: max(0, h-2), W: w, H: min(2, h)}
	style := tcell.StyleDefault.Reverse(true)
	terminal.Fill(cb, panel, style)
	terminal.Put(cb, 0, panel.Y, "DevTools | Esc close", style, panel)
}
