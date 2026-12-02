package engine

import (
	"io"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

type BorderGlyphs = core.BorderGlyphs

var (
	BorderSingle  = core.SingleBorder
	BorderRounded = core.RoundedBorder
	BorderDouble  = core.DoubleBorder
	BorderThick   = core.ThickBorder
	BorderASCII   = core.ASCIIBorder
)

type Canvas = terminal.Canvas

type Renderer interface {
	Draw(screen tcell.Screen, rt *Runtime, diagnostic string)
}

type RendererFunc func(screen tcell.Screen, rt *Runtime, diagnostic string)

func (f RendererFunc) Draw(screen tcell.Screen, rt *Runtime, diagnostic string) {
	f(screen, rt, diagnostic)
}

type Clipboard = terminal.Clipboard

type OSC52Clipboard = terminal.OSC52Clipboard

func NewOSC52Clipboard(out io.Writer) *OSC52Clipboard {
	return terminal.NewOSC52Clipboard(out)
}

type StateObserver = state.Observer

func (r *Runtime) ClipboardAdapter() Clipboard {
	if r.Clipboard == nil {
		r.Clipboard = NewOSC52Clipboard(nil)
	}
	return r.Clipboard
}

func (r *Runtime) notifyState(key string, oldVal, newVal any) {
	state.Notify(r.StateObservers, key, oldVal, newVal)
}
