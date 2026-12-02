package engine

import (
	"errors"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/render"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	utext "github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/gdamore/tcell/v2"
)

type Theme = core.Theme

func DefaultTheme() Theme    { return core.DefaultTheme() }
func TokyoNightTheme() Theme { return core.TokyoNightTheme() }
func CatppuccinTheme() Theme { return core.CatppuccinTheme() }
func DraculaTheme() Theme    { return core.DraculaTheme() }
func NordTheme() Theme       { return core.NordTheme() }

func themeStyle(theme Theme, n *Node, focused bool) tcell.Style {
	return render.ThemeStyle(theme, n, focused)
}

func put(s tcell.Screen, x, y int, text string, st tcell.Style, clip Rect) {
	terminal.Put(s, x, y, text, st, clip)
}

func putRune(s tcell.Screen, x, y int, r rune, st tcell.Style, clip Rect) {
	terminal.PutRune(s, x, y, r, st, clip)
}

func fill(s tcell.Screen, r Rect, st tcell.Style) {
	terminal.Fill(s, r, st)
}

func (r *Runtime) text(n *Node) string {
	if key := str(n, "bind", ""); key != "" {
		if v, ok := r.Data[key].(string); ok {
			return v
		}
	}
	return str(n, "text", "")
}

func (r *Runtime) Items(n *Node) []any {
	if key := str(n, "source", ""); key != "" {
		if a, ok := r.Data[key].([]any); ok {
			return a
		}
	}
	a, _ := n.Props["items"].([]any)
	return a
}

func (r *Runtime) items(n *Node) []any { return r.Items(n) }

func contentRect(n *Node) Rect { return layout.ContentRect(n) }

func (r *Runtime) scrollDigest() uint64 { return layout.ScrollDigest(r.Root, r.State) }

func borderGlyphsFor(n *Node) (bool, BorderGlyphs) { return render.BorderGlyphsFor(n) }

func (r *Runtime) InvalidateScreen() {
	if r != nil && r.cellBuf != nil {
		r.cellBuf.Invalidate()
	}
}

func (r *Runtime) syncLayoutText() bool { return layout.SyncLayoutText(r.Root, r.Data) }

func (r *Runtime) Layout(w, h int) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	w, h = max(0, w), max(0, h)
	r.syncLayoutText()
	layout.Layout(r.Root, w, h)
	layout.ApplyScroll(r.Root, r.State)
	r.layoutValid = true
	r.lastLayoutW = w
	r.lastLayoutH = h
	r.lastLayoutRev = r.Revision
	r.lastScrollDigest = r.scrollDigest()
	return nil
}

func (r *Runtime) Draw(s tcell.Screen, diagnostic string) {
	w, h := s.Size()
	if r.Inline && r.InlineHeight > 0 && r.InlineHeight < h {
		h = r.InlineHeight
	}
	sd := r.scrollDigest()
	textChanged := r.syncLayoutText()
	if textChanged || !r.layoutValid || r.lastLayoutW != w || r.lastLayoutH != h || r.lastLayoutRev != r.Revision || r.lastScrollDigest != sd {
		_ = r.Layout(w, h)
	}
	r.ReconcileFocus()
	if r.cellBuf == nil {
		r.cellBuf = &render.CellBuffer{}
	}
	render.Draw(r.widgetContext(), r.cellBuf, s, w, h, diagnostic)
}

func (r *Runtime) applyScroll(n *Node) { layout.ApplyScroll(n, r.State) }

func plainText(n *Node) string { return layout.PlainText(n) }

func cachedLineSpans(n *Node, text string, width int, wrap bool, limit int) []utext.WrappedLine {
	return render.CachedLineSpans(n, text, width, wrap, limit)
}

func paintText(screen tcell.Screen, n *Node, text string, base tcell.Style, cr, clip Rect) {
	render.PaintText(screen, n, text, base, cr, clip)
}

func TextWidth(s string) int                           { return utext.TextWidth(s) }
func textWidth(s string) int                           { return utext.TextWidth(s) }
func graphemes(s string) []string                      { return utext.Graphemes(s) }
func Lines(text string, width int, wrap bool) []string { return utext.Lines(text, width, wrap) }
func LimitedLines(text string, width int, wrap bool, limit int) []string {
	return utext.LimitedLines(text, width, wrap, limit)
}
