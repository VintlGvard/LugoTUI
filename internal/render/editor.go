package render

import (
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/VintlGvard/LugoTUI/internal/widgets/primitives"
	"github.com/gdamore/tcell/v2"
)

func paintEditor(ctx *widgets.Context, target *CellBuffer, n *widgets.Node, ws *state.WidgetState, st tcell.Style, outer core.Rect, focused bool) (int, int, bool) {
	cr := editors.Rect(n, ws)
	clip, prefixClip := cr.Intersect(n.Clip), outer.Intersect(n.Clip)
	lines := editors.Visual(n, ws, cr.W, true)
	ws.Cursor = max(0, min(ws.Cursor, len(lines.Clusters)))
	pos, dx, dy := lines.CursorView(cr, ws)
	lines.StoreOrigin(ws, dx, dy)
	a, b := min(ws.Anchor, ws.Cursor), max(ws.Anchor, ws.Cursor)
	var spans []state.EditorPaintRange
	if marks := ws.LiveMarks(); marks != nil && !widgets.IsSensitiveNode(n) {
		spans = marks.Paint
	}
	first, last := lines.RowRange(prefixClip.Y-cr.Y+dy, prefixClip.H)
	for row := first; row < last; row++ {
		line := lines.Rows[row]
		y := cr.Y + row - dy
		if cr.X > outer.X {
			terminal.Put(target, outer.X, y, lines.LinePrefix(n, line.Number), st, prefixClip)
		}
		if y < clip.Y || y >= clip.Y+clip.H {
			continue
		}
		start, end := lines.VisibleColumns(line, clip.X-cr.X+dx, clip.X+clip.W-cr.X+dx)
		x := cr.X + lines.Column(line.Start, start) - dx
		for i := start; i < end; i++ {
			w := lines.Column(i, i+1)
			left := x
			x += w
			if w == 0 || left < clip.X || x > clip.X+clip.W {
				continue
			}
			style := st
			for _, span := range spans {
				if i >= span.Start && i < span.End {
					style = terminal.ApplyStyle(style, span.Style, ctx.Capabilities)
				}
			}
			if a >= 0 && i >= a && i < b {
				style = style.Reverse(true)
			}
			glyph := lines.Glyph(i)
			first, size := utf8.DecodeRuneInString(glyph)
			target.PutCellWidth(left, y, first, glyph[size:], w, style)
		}
	}
	if ws.Value == "" {
		paintEditorPlaceholder(target, n, cr, clip, st.Dim(true))
	}
	if focused {
		if suffix := editors.Suggestion(n, ws); suffix != "" {
			end := lines.Position(len(lines.Clusters))
			terminal.Put(target, cr.X+end[0]-dx, cr.Y+end[1]-dy, suffix, st.Dim(true), clip)
		}
	}
	x, y := cr.X+pos[0]-dx, cr.Y+pos[1]-dy
	return x, y, focused && paintEditorCursor(ctx, target, n, x, y, clip, st)
}

func paintEditorPlaceholder(target tcell.Screen, n *widgets.Node, cr, clip core.Rect, st tcell.Style) {
	placeholder := widgets.Str(n, "placeholder", "")
	if placeholder == "" || cr.W == 0 || clip.H == 0 {
		return
	}
	for row, line := range text.WrapLines(placeholder, cr.W, widgets.Str(n, "wrap", "") != "none", clip.Y+clip.H-cr.Y) {
		terminal.Put(target, cr.X, cr.Y+row, line.Text, st, clip)
	}
}

func paintEditorCursor(ctx *widgets.Context, target tcell.Screen, n *widgets.Node, x, y int, clip core.Rect, st tcell.Style) bool {
	if x < clip.X || x >= clip.X+clip.W || y < clip.Y || y >= clip.Y+clip.H {
		return false
	}
	mode := widgets.Str(n, "cursor_mode", "blink")
	if mode == "hidden" || mode == "hide" {
		return false
	}
	p := primitives.EnsureState(ctx, n)
	if mode == "blink" && p.CursorBlinked && !ctx.WindowUnfocused {
		return false
	}
	if cch := widgets.Str(n, "cursor_char", ""); cch != "" {
		terminal.Put(target, x, y, cch, st.Reverse(true), clip)
	}
	return true
}
