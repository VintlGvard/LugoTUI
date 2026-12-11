package runtime

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/render"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

type devTools struct {
	toggle     terminal.KeySpec
	ipcDebug   bool
	open       bool
	mouseLatch bool
	page       devPage
	selected   int
	limit      int
	visible    int
	offset     int
	telemetry  *devTelemetry
	model      []devModelField
}

type devPage uint8

const (
	devTreePage devPage = iota
	devRuntimePage
	devEventsPage
	devModelPage
	devPageCount
)

func (r *Runtime) EnableDevTools(toggle terminal.KeySpec, paths [][]string) {
	if r.devTools == nil {
		r.devTools = &devTools{}
	}
	r.devTools.toggle = toggle
	for _, path := range paths {
		r.devTools.model = append(r.devTools.model, newDevModelField(path))
	}
	r.markDevBindings()
}

func (r *Runtime) TakeDevTools(previous *Runtime) {
	r.devTools, previous.devTools = previous.devTools, nil
	r.markDevBindings()
}

func (r *Runtime) DevToolsOpen() bool {
	return r != nil && r.devTools != nil && r.devTools.open
}

func (r *Runtime) DevToolsCaptures(event tcell.Event) bool {
	d := r.devTools
	if d == nil {
		return false
	}
	switch event.(type) {
	case *tcell.EventKey:
		return d.open
	case *tcell.EventMouse:
		return d.open || d.mouseLatch
	default:
		return false
	}
}

func (d *devTools) show() {
	d.open = true
	if d.telemetry == nil {
		d.telemetry = &devTelemetry{}
	}
}

func (d *devTools) key(e *tcell.EventKey) {
	if e == nil {
		return
	}
	if e.Key() == tcell.KeyEscape || d.toggle.Matches(e) {
		d.open = false
		if !d.ipcDebug {
			d.telemetry = nil
		}
		d.page, d.selected, d.offset = devTreePage, 0, 0
		return
	}
	switch e.Key() {
	case tcell.KeyTab:
		d.page = (d.page + 1) % devPageCount
		d.offset = 0
	case tcell.KeyUp:
		d.move(-1)
	case tcell.KeyDown:
		d.move(1)
	case tcell.KeyPgUp:
		d.move(-max(1, d.visible))
	case tcell.KeyPgDn:
		d.move(max(1, d.visible))
	case tcell.KeyHome:
		d.move(-d.limit)
	case tcell.KeyEnd:
		d.move(d.limit)
	}
}

func (d *devTools) move(delta int) {
	if d.page == devTreePage {
		d.selected = min(d.limit, max(0, d.selected+delta))
	} else {
		d.offset = min(d.limit, max(0, d.offset+delta))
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

type devPane struct {
	cb    *render.CellBuffer
	rect  core.Rect
	style tcell.Style
}

func (p devPane) put(row int, label string, selected bool) {
	if row < 0 || row >= p.rect.H {
		return
	}
	style := p.style
	if selected {
		style = style.Bold(true).Underline(true)
	}
	terminal.Put(p.cb, p.rect.X, p.rect.Y+row, label, style, p.rect)
}

func (r *Runtime) drawDevTools(cb *render.CellBuffer, w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	panelH := min(h, max(6, h*2/3))
	box := core.Rect{Y: h - panelH, W: w, H: panelH}
	if w >= 64 {
		width := min(60, max(42, w/2))
		box = core.Rect{X: w - width, W: width, H: h}
	}
	pane := devPane{cb: cb, rect: box, style: tcell.StyleDefault.Reverse(true)}
	if r.devTools.page == devTreePage {
		r.drawDevTree(pane)
		return
	}
	terminal.Fill(cb, box, pane.style)
	switch r.devTools.page {
	case devRuntimePage:
		r.drawDevRuntime(pane, w, h)
	case devEventsPage:
		pane.put(0, "DevTools | Events | Tab/Esc", true)
		r.devTools.drawLines(pane, r.devTools.telemetry.eventLines())
	case devModelPage:
		pane.put(0, "DevTools | Model | Tab/Esc", true)
		r.devTools.drawLines(pane, r.devModelLines())
	}
}
