package collections

import (
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func handleViewportKey(n *widgets.Node, st *state.WidgetState, e *tcell.EventKey) bool {
	key := e.Key()
	if key == tcell.KeyRune {
		switch e.Rune() {
		case 'k':
			key = tcell.KeyUp
		case 'j':
			key = tcell.KeyDown
		case 'h':
			key = tcell.KeyLeft
		case 'l':
			key = tcell.KeyRight
		case 'g':
			key = tcell.KeyHome
		case 'G':
			key = tcell.KeyEnd
		case 'd':
			key = tcell.KeyCtrlD
		case 'u':
			key = tcell.KeyCtrlU
		}
	}
	x, y := st.ScrollX, st.Scroll
	page := max(1, widgets.ViewportArea(n).H)
	switch key {
	case tcell.KeyUp:
		y--
	case tcell.KeyDown:
		y++
	case tcell.KeyPgUp:
		y -= page
	case tcell.KeyPgDn:
		y += page
	case tcell.KeyHome:
		x, y = 0, 0
	case tcell.KeyEnd:
		if st.ScrollBox != nil {
			y = st.ScrollBox.MaxY
		}
	case tcell.KeyLeft:
		x--
	case tcell.KeyRight:
		x++
	case tcell.KeyCtrlD:
		y += max(1, page/2)
	case tcell.KeyCtrlU:
		y -= max(1, page/2)
	default:
		return false
	}
	layout.MoveScroll(st, x, y)
	return true
}

func handleViewportMouse(n *widgets.Node, st *state.WidgetState, e *tcell.EventMouse) {
	x, y := e.Position()
	switch e.Buttons() {
	case tcell.Button1:
		layout.JumpScrollbar(n, st, x, y)
	case tcell.WheelUp:
		layout.MoveScroll(st, st.ScrollX, st.Scroll-1)
	case tcell.WheelDown:
		layout.MoveScroll(st, st.ScrollX, st.Scroll+1)
	case tcell.WheelLeft:
		layout.MoveScroll(st, st.ScrollX-1, st.Scroll)
	case tcell.WheelRight:
		layout.MoveScroll(st, st.ScrollX+1, st.Scroll)
	}
}
