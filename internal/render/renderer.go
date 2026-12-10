package render

import (
	"fmt"
	"io"
	"sort"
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
	start := sort.Search(len(positions)-1, func(i int) bool { return positions[i][1] >= scroll })
	end := sort.Search(len(positions)-1, func(i int) bool { return positions[i][1] >= scroll+height })
	return start, max(start, end)
}

func resolveSelectionStyle(base tcell.Style, theme core.Theme, cap terminal.CapabilityProfile) tcell.Style {
	if cap.NoColor || cap.Colors < 16 {
		return base.Reverse(true)
	}
	tokens := core.ResolveThemeTokens(theme)
	st := base
	applied := false
	if tokens.SelectionForeground != "" {
		st = st.Foreground(terminal.ResolveColor(tokens.SelectionForeground, cap))
		applied = true
	}
	if tokens.SelectionBackground != "" {
		st = st.Background(terminal.ResolveColor(tokens.SelectionBackground, cap))
		applied = true
	}
	if !applied {
		return st.Reverse(true)
	}
	return st
}

func resolveNodeCursorStyle(n *widgets.Node, allowBlink bool) tcell.CursorStyle {
	if n == nil || n.Props == nil {
		return tcell.CursorStyleDefault
	}
	var cs core.CursorStyle
	switch v := n.Props["cursor_style"].(type) {
	case core.CursorStyle:
		cs = v
	case string:
		cs = core.CursorStyle(v)
	}
	if cs == "" || cs == core.CursorDefault {
		return tcell.CursorStyleDefault
	}
	mode := widgets.Str(n, "cursor_mode", widgets.Str(n, "mode", "blink"))
	blink := allowBlink && (mode == "" || mode == "blink")
	resolved := terminal.ResolveCursorStyle(cs, blink)
	if !allowBlink {
		switch resolved {
		case tcell.CursorStyleBlinkingBlock:
			return tcell.CursorStyleSteadyBlock
		case tcell.CursorStyleBlinkingBar:
			return tcell.CursorStyleSteadyBar
		case tcell.CursorStyleBlinkingUnderline:
			return tcell.CursorStyleSteadyUnderline
		}
	}
	return resolved
}

func Draw(ctx *widgets.Context, cb *CellBuffer, s tcell.Screen, w, h int, diagnostic string) (paintedModal bool) {
	cap := ctx.Capabilities
	if !cap.Known && cap.Name == "" {
		cap = terminal.DetectCapabilities(s)
	}
	cb.SetCapabilities(cap)
	cb.Begin(s, w, h)
	cb.CustomCursorChanged = false
	target := tcell.Screen(cb)
	overlays := ctx.Overlays
	if overlays == nil || overlays.Root != ctx.Root || overlays.Rev != ctx.Revision {
		widgets.FillOverlayIndex(&cb.overlays, ctx.Root, ctx.Revision, 0)
		overlays = &cb.overlays
	}
	var modalScope *widgets.Node
	var activeModal *widgets.Node
	if overlays != nil {
		modalScope = overlays.ActiveScope()
		activeModal = overlays.ActiveModal()
	}
	cursorVisible := false
	cursorX, cursorY := -1, -1
	cursorStyle := tcell.CursorStyleDefault
	var paint func(*widgets.Node, tcell.Style, *widgets.Node)
	paint = func(n *widgets.Node, bgStyle tcell.Style, entryRoot *widgets.Node) {
		if n == nil || widgets.Hidden(n) || n.Clip.W == 0 || n.Clip.H == 0 {
			return
		}
		if n != entryRoot && overlays.IsPortal(n) {
			return
		}
		paintedModal = paintedModal || n == activeModal
		if backdrop := strings.ToLower(strings.TrimSpace(widgets.Str(n, "backdrop", ""))); backdrop != "" && backdrop != "none" && backdrop != "false" {
			resolvedTheme := core.ResolveThemeTokens(ctx.Theme)
			screenRect := core.Rect{X: 0, Y: 0, W: w, H: h}
			if backdrop == "dim" {
				cb.DimRect(screenRect, resolvedTheme.ScrimAlpha)
			} else {
				scrimSpec := resolvedTheme.ScrimColor
				if backdrop != "scrim" && backdrop != "true" {
					scrimSpec = widgets.Str(n, "backdrop", "")
				}
				cb.BlendRect(screenRect, terminal.ResolveColor(scrimSpec, cap), resolvedTheme.ScrimAlpha)
			}
		}
		st := ThemeStyleWithCapabilities(ctx.Theme, n, ctx.Focus == n.ID, cap)
		if ctx.Hovered != "" && ctx.Hovered == n.ID && !widgets.Flag(n, "disabled") {
			if hfg := widgets.Str(n, "hover_fg", ""); hfg != "" {
				st = st.Foreground(terminal.ResolveColor(hfg, cap))
			}
			if hbg := widgets.Str(n, "hover_bg", ""); hbg != "" {
				st = st.Background(terminal.ResolveColor(hbg, cap))
			}
		}
		forceFill := widgets.Str(n, "position", "") == "absolute" || widgets.Num(n, "z_index", 0) != 0 || widgets.Flag(n, "modal") || widgets.IsPortalNode(n)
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
				borderSt = borderSt.Foreground(terminal.ResolveColor(bfg, cap))
			}
			if bbg := widgets.Str(n, "border_bg", ""); bbg != "" {
				borderSt = borderSt.Background(terminal.ResolveColor(bbg, cap))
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
			if rect.W >= 1 && rect.H >= 1 {
				if sides.Top && sides.Left && (!sides.Right || rect.W >= 2) && (!sides.Bottom || rect.H >= 2) {
					terminal.PutRune(target, x0, y0, bg.TopLeft, borderSt, n.Clip)
				}
				if sides.Top && sides.Right && (!sides.Left || rect.W >= 2) && (!sides.Bottom || rect.H >= 2) {
					terminal.PutRune(target, x1, y0, bg.TopRight, borderSt, n.Clip)
				}
				if sides.Bottom && sides.Left && (!sides.Right || rect.W >= 2) && (!sides.Top || rect.H >= 2) {
					terminal.PutRune(target, x0, y1, bg.BottomLeft, borderSt, n.Clip)
				}
				if sides.Bottom && sides.Right && (!sides.Left || rect.W >= 2) && (!sides.Top || rect.H >= 2) {
					terminal.PutRune(target, x1, y1, bg.BottomRight, borderSt, n.Clip)
				}
			}
			title := widgets.Str(n, "title", "")
			if title != "" && sides.Top && rect.W >= 3 {
				titleSt := borderSt
				if tfg := widgets.Str(n, "title_fg", ""); tfg != "" {
					titleSt = titleSt.Foreground(terminal.ResolveColor(tfg, cap))
				}
				terminal.Put(target, rect.X+2, rect.Y, title, titleSt, n.Clip.Intersect(core.Rect{X: rect.X + 1, Y: rect.Y, W: max(0, rect.W-2), H: 1}))
			}
		}
		cr := widgets.ContentRect(n)
		clip := cr.Intersect(n.Clip)
		ws := ctx.State[n.ID]
		if n.Cache.Scrollbar && ws != nil && ws.ScrollBox != nil {
			paintScrollbar(target, cr, clip, st, ws.Scroll, ws.ScrollBox.MaxY)
		}
		if n.CustomPaint != nil {
			cb.canvas = canvasImpl{
				screen:  target,
				cb:      cb,
				cr:      cr,
				clip:    clip,
				focused: ctx.Focus == n.ID,
				baseSt:  st,
			}
			n.CustomPaint(&cb.canvas)
			cursorSet := cb.canvas.cursorSet && !cb.canvas.cursorHidden
			if cursorSet != n.Cache.CustomCursorSet || cursorSet &&
				(cb.canvas.cursorX != n.Cache.CustomCursorX || cb.canvas.cursorY != n.Cache.CustomCursorY) {
				cb.CustomCursorChanged = true
				n.Cache.CustomCursorSet = cursorSet
				n.Cache.CustomCursorX, n.Cache.CustomCursorY = cb.canvas.cursorX, cb.canvas.cursorY
			}
			if cb.canvas.cursorSet && !cb.canvas.cursorHidden && ctx.Focus == n.ID && n.ID != "" && widgets.NodeInSubtree(modalScope, n) {
				gx, gy := cr.X+cb.canvas.cursorX, cr.Y+cb.canvas.cursorY
				if gx >= clip.X && gx < clip.X+clip.W && gy >= clip.Y && gy < clip.Y+clip.H {
					cursorVisible = true
					cursorX, cursorY = gx, gy
					if cb.canvas.cursorStyleSet {
						cursorStyle = terminal.ResolveCursorStyle(cb.canvas.cursorStyle, true)
					} else {
						cursorStyle = resolveNodeCursorStyle(n, !ctx.WindowUnfocused)
					}
				}
			}
			cb.canvas.screen = nil
			cb.canvas.cb = nil
			for _, c := range widgets.SortedChildren(n) {
				paint(c, st, entryRoot)
			}
			return
		}
		def, _ := widgets.DefaultRegistry().Lookup(n.Type)
		handled := def.Paint != nil
		if handled {
			if n.Type == "text" && ctx.Selection.ValidFor(n.ID, ctx.Revision) && !ctx.Selection.Empty() {
				widgets.PaintTextWithSelection(target, n, ctx.Text(n), st, resolveSelectionStyle(st, ctx.Theme, cap), ctx.Selection.Range, cr, clip)
			} else {
				def.Paint(target, n, ctx.Text(n), st, cr, clip)
			}
		}
		if handled || collections.Paint(ctx, target, n, st, cr, clip) || primitives.Paint(ctx, target, n, st, cr, clip) {
			if n.Type == "cursor" && ctx.Focus == n.ID && n.ID != "" && widgets.NodeInSubtree(modalScope, n) {
				mode := widgets.Str(n, "mode", "blink")
				if mode != "hidden" && mode != "hide" {
					if cs := resolveNodeCursorStyle(n, !ctx.WindowUnfocused); cs != tcell.CursorStyleDefault {
						p := primitives.EnsureState(ctx, n)
						if (mode != "blink" || !p.CursorBlinked || ctx.WindowUnfocused) && cr.X >= clip.X && cr.X < clip.X+clip.W && cr.Y >= clip.Y && cr.Y < clip.Y+clip.H {
							cursorVisible = true
							cursorX, cursorY = cr.X, cr.Y
							cursorStyle = cs
						}
					}
				}
			}
			for _, c := range widgets.SortedChildren(n) {
				paint(c, st, entryRoot)
			}
			return
		}
		switch n.Type {
		case "custom":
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
							ls = ls.Foreground(terminal.ResolveColor(sfg, cap)).Reverse(false)
						}
						if sbg := widgets.Str(n, "selected_bg", ""); sbg != "" {
							ls = ls.Background(terminal.ResolveColor(sbg, cap)).Reverse(false)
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
				ws.Scroll = editors.CursorScroll(n, cr, pos, ws.Scroll)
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
					widgets.PaintText(target, n, editors.Display(n, ws), st.Dim(true), cr, clip)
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
				if ctx.Focus == n.ID && widgets.NodeInSubtree(modalScope, n) {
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
							if mode != "blink" || !p.CursorBlinked || ctx.WindowUnfocused {
								cursorVisible = true
								cursorX, cursorY = x, y
								cursorStyle = resolveNodeCursorStyle(n, !ctx.WindowUnfocused)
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
			paint(c, st, entryRoot)
		}
	}
	if overlays != nil {
		for _, entry := range overlays.Entries {
			paint(entry.Node, tcell.StyleDefault, entry.Node)
		}
	}
	if diagnostic != "" && h > 0 {
		st := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorMaroon)
		terminal.Fill(target, core.Rect{X: 0, Y: h - 1, W: w, H: 1}, st)
		terminal.Put(target, 0, h-1, diagnostic, st, core.Rect{X: 0, Y: h - 1, W: w, H: 1})
		if cursorY == h-1 {
			cursorVisible = false
			cursorX, cursorY = -1, -1
			cursorStyle = tcell.CursorStyleDefault
		}
	}
	cellsChanged := cb.Flush(s)
	cursorChanged := cb.SyncCursorWithStyle(s, cursorVisible, cursorX, cursorY, cursorStyle, cap)
	if cellsChanged || cursorChanged {
		showScreen(s, cellsChanged && !ctx.Inline && cap.SyncOutput)
	}
	return paintedModal
}

func showScreen(s tcell.Screen, sync bool) {
	if sync && s != nil {
		if tty, ok := s.Tty(); ok && tty != nil {
			if _, err := io.WriteString(tty, terminal.SyncOutputBegin); err == nil {
				defer func() {
					_, _ = io.WriteString(tty, terminal.SyncOutputEnd)
				}()
			}
		}
	}
	s.Show()
}
