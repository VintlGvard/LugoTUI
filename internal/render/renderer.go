package render

import (
	"fmt"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	utext "github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/VintlGvard/LugoTUI/internal/widgets/primitives"
	"github.com/gdamore/tcell/v2"
)

func visibleEditorRange(positions [][2]int, scroll, height int) (int, int) {
	if len(positions) <= 1 || height <= 0 {
		return 0, 0
	}
	start, end := len(positions)-1, len(positions)-1
	for i := 0; i < len(positions)-1; i++ {
		if positions[i][1] >= scroll {
			start = i
			break
		}
	}
	for i := start; i < len(positions)-1; i++ {
		if positions[i][1] >= scroll+height {
			end = i
			break
		}
	}
	return start, end
}

func Draw(ctx *widgets.Context, cb *CellBuffer, s tcell.Screen, w, h int, diagnostic string) {
	cb.Begin(s, w, h)
	target := tcell.Screen(cb)
	cursorVisible := false
	cursorX, cursorY := -1, -1
	var paint func(*widgets.Node, tcell.Style)
	paint = func(n *widgets.Node, bgStyle tcell.Style) {
		if widgets.Flag(n, "hidden") || n.Clip.W == 0 || n.Clip.H == 0 {
			return
		}
		st := ThemeStyle(ctx.Theme, n, ctx.Focus == n.ID)
		forceFill := widgets.Str(n, "position", "") == "absolute" || widgets.Num(n, "z_index", 0) != 0 || widgets.Flag(n, "modal")
		if forceFill || st != bgStyle {
			terminal.Fill(target, n.Clip, st)
		}
		rect := n.Rect
		sides := widgets.NodeBorderSides(n)
		if hasB, bg := BorderGlyphsFor(n); hasB && rect.W >= 1 && rect.H >= 1 {
			borderSt := st
			bfg := widgets.Str(n, "border_fg", widgets.Str(n, "border_color", ""))
			if bfg == "" {
				bfg = ctx.Theme.BorderForeground
			}
			if bfg != "" {
				borderSt = borderSt.Foreground(tcell.GetColor(bfg))
			}
			if bbg := widgets.Str(n, "border_bg", ""); bbg != "" {
				borderSt = borderSt.Background(tcell.GetColor(bbg))
			}
			x0, x1 := rect.X, rect.X+rect.W-1
			y0, y1 := rect.Y, rect.Y+rect.H-1
			if sides.Top {
				for x := x0; x <= x1; x++ {
					terminal.PutRune(target, x, y0, bg.Top, borderSt, n.Clip)
				}
			}
			if sides.Bottom && (!sides.Top || rect.H >= 2) {
				for x := x0; x <= x1; x++ {
					terminal.PutRune(target, x, y1, bg.Bottom, borderSt, n.Clip)
				}
			}
			if sides.Left {
				for y := y0; y <= y1; y++ {
					terminal.PutRune(target, x0, y, bg.Left, borderSt, n.Clip)
				}
			}
			if sides.Right && (!sides.Left || rect.W >= 2) {
				for y := y0; y <= y1; y++ {
					terminal.PutRune(target, x1, y, bg.Right, borderSt, n.Clip)
				}
			}
			if rect.W >= 2 && rect.H >= 2 {
				if sides.Top && sides.Left {
					terminal.PutRune(target, x0, y0, bg.TopLeft, borderSt, n.Clip)
				}
				if sides.Top && sides.Right {
					terminal.PutRune(target, x1, y0, bg.TopRight, borderSt, n.Clip)
				}
				if sides.Bottom && sides.Left {
					terminal.PutRune(target, x0, y1, bg.BottomLeft, borderSt, n.Clip)
				}
				if sides.Bottom && sides.Right {
					terminal.PutRune(target, x1, y1, bg.BottomRight, borderSt, n.Clip)
				}
			}
			title := widgets.Str(n, "title", "")
			if title != "" && sides.Top && rect.W >= 3 {
				titleSt := borderSt
				if tfg := widgets.Str(n, "title_fg", ""); tfg != "" {
					titleSt = titleSt.Foreground(tcell.GetColor(tfg))
				}
				terminal.Put(target, rect.X+2, rect.Y, title, titleSt, n.Clip.Intersect(core.Rect{X: rect.X + 1, Y: rect.Y, W: max(0, rect.W-2), H: 1}))
			}
		}
		cr := widgets.ContentRect(n)
		clip := cr.Intersect(n.Clip)
		ws := ctx.State[n.ID]
		if n.CustomPaint != nil {
			cv := &canvasImpl{
				screen:  target,
				cr:      cr,
				clip:    clip,
				focused: ctx.Focus == n.ID,
				baseSt:  st,
			}
			n.CustomPaint(cv)
			for _, c := range widgets.SortedChildren(n) {
				paint(c, st)
			}
			return
		}
		if collections.Paint(ctx, target, n, st, cr, clip) || primitives.Paint(ctx, target, n, st, cr, clip) {
			for _, c := range widgets.SortedChildren(n) {
				paint(c, st)
			}
			return
		}
		switch n.Type {
		case "custom":
		case "text", "button":
			txt := ctx.Text(n)
			if n.Type == "button" {
				prefix, suffix := widgets.ButtonAffixes(n)
				reqW := utext.TextWidth(txt) + utext.TextWidth(prefix) + utext.TextWidth(suffix)
				compact := strings.TrimSpace(prefix) + strings.TrimSpace(suffix)
				if cr.W > 0 {
					if cr.W >= reqW {
						txt = prefix + txt + suffix
					} else if cr.W >= utext.TextWidth(prefix)+utext.TextWidth(suffix) {
						avail := cr.W - utext.TextWidth(prefix) - utext.TextWidth(suffix)
						txt = prefix + utext.Truncate(txt, avail) + suffix
					} else if compact != "" && cr.W >= utext.TextWidth(compact) {
						txt = compact
					} else if compact != "" {
						txt = string([]rune(compact)[:1])
					} else {
						txt = ""
					}
				} else {
					txt = prefix + txt + suffix
				}
			}
			PaintText(target, n, txt, st, cr, clip)
		case "list":
			if ws != nil {
				items := ctx.Items(n)
				ws.Selected = max(0, min(ws.Selected, len(items)-1))
				if ws.Selected < ws.Scroll {
					ws.Scroll = ws.Selected
				}
				if ws.Selected >= ws.Scroll+cr.H {
					ws.Scroll = max(0, ws.Selected-cr.H+1)
				}
				cursorPrefix := widgets.Str(n, "cursor_prefix", "")
				if cursorPrefix == "" && widgets.Flag(n, "show_cursor") {
					cursorPrefix = "❯ "
				}
				for y := 0; y < cr.H && y+ws.Scroll < len(items); y++ {
					index := y + ws.Scroll
					ls := st
					if index == ws.Selected {
						ls = ls.Reverse(true)
						if sfg := widgets.Str(n, "selected_fg", ""); sfg != "" {
							ls = ls.Foreground(tcell.GetColor(sfg)).Reverse(false)
						}
						if sbg := widgets.Str(n, "selected_bg", ""); sbg != "" {
							ls = ls.Background(tcell.GetColor(sbg)).Reverse(false)
						}
						if widgets.Flag(n, "selected_bold") {
							ls = ls.Bold(true)
						}
					}
					terminal.Fill(target, core.Rect{X: cr.X, Y: cr.Y + y, W: cr.W, H: 1}.Intersect(clip), ls)
					itemText, _ := collections.Label(items[index])
					if _, isStr := items[index].(string); !isStr {
						if _, isMap := items[index].(map[string]any); !isMap {
							itemText = fmt.Sprint(items[index])
						}
					}
					if cursorPrefix != "" {
						if index == ws.Selected {
							itemText = cursorPrefix + itemText
						} else {
							itemText = strings.Repeat(" ", utext.TextWidth(cursorPrefix)) + itemText
						}
					}
					terminal.Put(target, cr.X, cr.Y+y, itemText, ls, clip)
				}
			}
		case "input", "textarea":
			if ws != nil {
				outer := cr
				cr = editors.Rect(n, ws)
				clip = cr.Intersect(n.Clip)
				gs, positions := editors.Index(n, ws, cr.W)
				ws.Cursor = max(0, min(ws.Cursor, len(gs)))
				pos := positions[ws.Cursor]
				if n.Type == "input" {
					if pos[0] < ws.Scroll {
						ws.Scroll = pos[0]
					}
					if pos[0] >= ws.Scroll+cr.W {
						ws.Scroll = max(0, pos[0]-cr.W+1)
					}
				} else {
					if pos[1] < ws.Scroll {
						ws.Scroll = pos[1]
					}
					if pos[1] >= ws.Scroll+cr.H {
						ws.Scroll = max(0, pos[1]-cr.H+1)
					}
				}
				prefixClip := outer.Intersect(n.Clip)
				line, previousRow := 1, -1
				for i, p := range positions {
					if cr.X == outer.X {
						break
					}
					if p[1] != previousRow {
						logical := 0
						if i == 0 || gs[i-1] == "\n" {
							logical = line
						}
						y := outer.Y + p[1]
						if n.Type == "textarea" {
							y -= ws.Scroll
						}
						terminal.Put(target, outer.X, y, editors.LinePrefix(n, ws.Value, logical), st, prefixClip)
						previousRow = p[1]
					}
					if i < len(gs) && gs[i] == "\n" {
						line++
					}
				}
				if ws.Value == "" {
					PaintText(target, n, editors.Display(n, ws), st.Dim(true), cr, clip)
				}
				start, end := 0, len(gs)
				if n.Type == "textarea" {
					start, end = visibleEditorRange(positions, ws.Scroll, cr.H)
				}
				for i := start; i < end; i++ {
					g := gs[i]
					if g == "\n" {
						continue
					}
					p := positions[i]
					x, y := cr.X+p[0], cr.Y+p[1]
					if n.Type == "input" {
						x -= ws.Scroll
					} else {
						y -= ws.Scroll
					}
					is := st
					if ws.Anchor >= 0 && i >= min(ws.Anchor, ws.Cursor) && i < max(ws.Anchor, ws.Cursor) {
						is = is.Reverse(true)
					}
					terminal.Put(target, x, y, g, is, clip)
				}
				if suffix := editors.Suggestion(n, ws); suffix != "" && ctx.Focus == n.ID {
					p := positions[len(gs)]
					x, y := cr.X+p[0], cr.Y+p[1]
					if n.Type == "input" {
						x -= ws.Scroll
					} else {
						y -= ws.Scroll
					}
					terminal.Put(target, x, y, suffix, st.Dim(true), clip)
				}
				if ctx.Focus == n.ID {
					x, y := cr.X+pos[0], cr.Y+pos[1]
					if n.Type == "input" {
						x -= ws.Scroll
					} else {
						y -= ws.Scroll
					}
					if x >= clip.X && x < clip.X+clip.W && y >= clip.Y && y < clip.Y+clip.H {
						mode := widgets.Str(n, "cursor_mode", "blink")
						if mode != "hidden" && mode != "hide" {
							p := primitives.EnsureState(ctx, n)
							if mode != "blink" || !p.CursorBlinked {
								cursorVisible = true
								cursorX, cursorY = x, y
								if cch := widgets.Str(n, "cursor_char", ""); cch != "" {
									terminal.Put(target, x, y, cch, st.Reverse(true), clip)
								}
							}
						}
					}
				}
			}
		}
		for _, c := range widgets.SortedChildren(n) {
			paint(c, st)
		}
	}
	paint(ctx.Root, tcell.StyleDefault)
	if diagnostic != "" && h > 0 {
		st := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorMaroon)
		terminal.Fill(target, core.Rect{X: 0, Y: h - 1, W: w, H: 1}, st)
		terminal.Put(target, 0, h-1, diagnostic, st, core.Rect{X: 0, Y: h - 1, W: w, H: 1})
		if cursorY == h-1 {
			cursorVisible = false
			cursorX, cursorY = -1, -1
		}
	}
	cellsChanged := cb.Flush(s)
	cursorChanged := cb.SyncCursor(s, cursorVisible, cursorX, cursorY)
	if cellsChanged || cursorChanged {
		s.Show()
	}
}
