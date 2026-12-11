package render

import (
	"io"
	"strings"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/VintlGvard/LugoTUI/internal/widgets/primitives"
	"github.com/VintlGvard/LugoTUI/internal/widgets/virtual"
	"github.com/gdamore/tcell/v2"
)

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

type OverlayPainter func(*CellBuffer, int, int)

type FrameMetrics struct {
	Paint, Flush time.Duration
	DirtyCells   int
}

func Draw(ctx *widgets.Context, cb *CellBuffer, s tcell.Screen, w, h int, diagnostic string) bool {
	return DrawFrame(ctx, cb, s, w, h, diagnostic, nil, nil)
}

func DrawFrame(ctx *widgets.Context, cb *CellBuffer, s tcell.Screen, w, h int, diagnostic string, overlay OverlayPainter, metrics *FrameMetrics) (paintedModal bool) {
	var started time.Time
	if metrics != nil {
		started = time.Now()
	}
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
	virtualRow, selectedRow := false, false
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
		st := ThemeStyleWithCapabilities(ctx.Theme, n, !virtualRow && ctx.Focus == n.ID, cap)
		if selectedRow {
			st = resolveSelectionStyle(st, ctx.Theme, cap)
		}
		if !virtualRow && ctx.Hovered != "" && ctx.Hovered == n.ID && !widgets.Flag(n, "disabled") {
			if hfg := widgets.Str(n, "hover_fg", ""); hfg != "" {
				st = st.Foreground(terminal.ResolveColor(hfg, cap))
			}
			if hbg := widgets.Str(n, "hover_bg", ""); hbg != "" {
				st = st.Background(terminal.ResolveColor(hbg, cap))
			}
		}
		forceFill := widgets.Str(n, "position", "") == "absolute" || widgets.Num(n, "z_index", 0) != 0 || widgets.Flag(n, "modal") || widgets.IsPortalNode(n)
		if n.Type != "toast_host" && (forceFill || st != bgStyle || n.Type == "toast" || n.Type == "tooltip") {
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
				for y := max(y0, n.Clip.Y); y <= min(y1, n.Clip.Y+n.Clip.H-1); y++ {
					terminal.PutRune(target, x0, y, bg.Left, borderSt, n.Clip)
				}
			}
			if sides.Right && (!sides.Left || rect.W >= 2) {
				for y := max(y0, n.Clip.Y); y <= min(y1, n.Clip.Y+n.Clip.H-1); y++ {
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
			paintScrollbar(target, widgets.ViewportArea(n), clip, st, ws.Scroll, ws.ScrollBox.MaxY)
		}
		if n.Type == "virtual_list" {
			if frame := virtual.VisibleFrame(ws); frame != nil {
				if len(frame.Rows) == 0 && frame.Err == nil {
					terminal.Put(target, frame.Body.X, frame.Body.Y, widgets.Str(n, "empty_text", "No items"), st, frame.Body.Intersect(clip))
				}
				virtualRow = true
				for _, row := range frame.Rows {
					selectedRow = ctx.Focus == n.ID && ws.Selected == row.Index
					paint(row.Node, st, row.Node)
				}
				virtualRow, selectedRow = false, false
			}
			return
		}
		if n.CustomPaint != nil {
			cb.canvas = canvasImpl{
				screen:  target,
				cb:      cb,
				cr:      cr,
				clip:    clip,
				focused: !virtualRow && ctx.Focus == n.ID,
				baseSt:  st,
			}
			n.CustomPaint(&cb.canvas)
			cursorSet := cb.canvas.cursorSet && !cb.canvas.cursorHidden
			if !virtualRow && (cursorSet != n.Cache.CustomCursorSet || cursorSet &&
				(cb.canvas.cursorX != n.Cache.CustomCursorX || cb.canvas.cursorY != n.Cache.CustomCursorY)) {
				cb.CustomCursorChanged = true
				n.Cache.CustomCursorSet = cursorSet
				n.Cache.CustomCursorX, n.Cache.CustomCursorY = cb.canvas.cursorX, cb.canvas.cursorY
			}
			if !virtualRow && cb.canvas.cursorSet && !cb.canvas.cursorHidden && ctx.Focus == n.ID && n.ID != "" && widgets.NodeInSubtree(modalScope, n) {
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
		handled := n.Type == "viewport" || def.Paint != nil || def.PaintState != nil
		if n.Type == "viewport" {
			paintViewport(ctx, cb, n, ws, st, clip, cap)
		} else if def.PaintState != nil {
			def.PaintState(widgets.PaintState{Data: ctx.Data, Widget: ws}, target, n, st, cr, clip)
		} else if handled {
			if n.Type == "badge" || n.Type == "toast" {
				st = widgets.BadgeStyle(n, &ctx.Theme, st, cap)
			}
			if virtualRow && n.Type == "text" {
				widgets.PaintPlacedText(target, n, ctx.Text(n), st, cr, clip)
			} else if !virtualRow && !ctx.Selection.Empty() && ctx.ValidTextSelection(n) {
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
		case "input", "textarea":
			if ws != nil {
				focused := ctx.Focus == n.ID && widgets.NodeInSubtree(modalScope, n)
				if x, y, visible := paintEditor(ctx, cb, n, ws, st, cr, focused); visible {
					cursorVisible = true
					cursorX, cursorY = x, y
					cursorStyle = resolveNodeCursorStyle(n, !ctx.WindowUnfocused)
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
	if overlay != nil {
		overlay(cb, w, h)
		cursorVisible, cursorX, cursorY, cursorStyle = false, -1, -1, tcell.CursorStyleDefault
	} else if diagnostic != "" && h > 0 {
		st := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorMaroon)
		terminal.Fill(target, core.Rect{X: 0, Y: h - 1, W: w, H: 1}, st)
		terminal.Put(target, 0, h-1, diagnostic, st, core.Rect{X: 0, Y: h - 1, W: w, H: 1})
		if cursorY == h-1 {
			cursorVisible = false
			cursorX, cursorY = -1, -1
			cursorStyle = tcell.CursorStyleDefault
		}
	}
	var dirty *int
	if metrics != nil {
		now := time.Now()
		metrics.Paint += now.Sub(started)
		started = now
		dirty = &metrics.DirtyCells
	}
	cellsChanged := cb.flush(s, dirty)
	cursorChanged := cb.SyncCursorWithStyle(s, cursorVisible, cursorX, cursorY, cursorStyle, cap)
	if cellsChanged || cursorChanged {
		showScreen(s, cellsChanged && !ctx.Inline && cap.SyncOutput)
	}
	if metrics != nil {
		metrics.Flush += time.Since(started)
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
