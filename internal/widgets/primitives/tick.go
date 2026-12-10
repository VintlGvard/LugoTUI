package primitives

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

func Tick(ctx *widgets.Context, now time.Time) error {
	if ctx.Root == nil {
		return nil
	}
	var nodes []*widgets.Node
	for original := range widgets.VisibleNodes(ctx.Root) {
		nodes = append(nodes, original)
	}
	for _, original := range nodes {
		n := original
		if ctx.Nodes != nil {
			n = ctx.Nodes[original.ID]
			if n == nil {
				continue
			}
		}
		switch n.Type {
		case "spinner", "progress", "timer", "stopwatch", "cursor", "input", "textarea":
		default:
			continue
		}
		p := EnsureState(ctx, n)
		frame, percent, blink := p.Frame, p.Percent, p.CursorBlinked
		clock := ""
		if n.Type == "timer" {
			clock = Clock(n, time.Duration(p.Duration*float64(time.Millisecond))-p.Elapsed, true)
		} else if n.Type == "stopwatch" {
			clock = Clock(n, p.Elapsed, false)
		}
		delta := time.Duration(0)
		if p.Initialized && !now.Before(p.Last) {
			delta = now.Sub(p.Last)
		}
		if !p.Initialized || !now.Before(p.Last) {
			p.Last = now
		}
		p.Initialized = true
		switch n.Type {
		case "cursor":
			mode := widgets.Str(n, "mode", "blink")
			if mode == "blink" {
				if ctx.WindowUnfocused {
					continue
				}
				speed := time.Duration(widgets.Num(n, "blink_speed", 530)) * time.Millisecond
				if speed <= 0 {
					speed = 530 * time.Millisecond
				}
				p.CursorElapsed += delta
				if p.CursorElapsed >= speed {
					if (p.CursorElapsed/speed)%2 != 0 {
						p.CursorBlinked = !p.CursorBlinked
					}
					p.CursorElapsed %= speed
				}
			} else {
				p.CursorBlinked = (mode == "hidden" || mode == "hide")
			}
		case "input", "textarea":
			if ctx.Focus == n.ID {
				mode := widgets.Str(n, "cursor_mode", "blink")
				if mode == "blink" {
					if ctx.WindowUnfocused {
						continue
					}
					speed := time.Duration(widgets.Num(n, "cursor_blink_speed", 530)) * time.Millisecond
					if speed <= 0 {
						speed = 530 * time.Millisecond
					}
					p.CursorElapsed += delta
					if p.CursorElapsed >= speed {
						if (p.CursorElapsed/speed)%2 != 0 {
							p.CursorBlinked = !p.CursorBlinked
						}
						p.CursorElapsed %= speed
					}
				} else {
					p.CursorBlinked = (mode == "hidden" || mode == "hide")
				}
			}
		case "spinner":
			if p.Running {
				interval := Interval(n)
				if interval <= 0 {
					interval = time.Millisecond
				}
				p.FrameElapsed += delta
				steps := p.FrameElapsed / interval
				p.FrameElapsed %= interval
				p.Frame = (p.Frame + int(steps%time.Duration(len(Frames(n))))) % len(Frames(n))
			}
		case "progress":
			p.ProgressElapsed += delta
			duration := time.Duration(widgets.Num(n, "duration", 250)) * time.Millisecond
			if duration <= 0 || !Bool(n, "animated", true) {
				p.Percent = p.Target
			} else {
				fraction := min(1, float64(p.ProgressElapsed)/float64(duration))
				p.Percent = p.From + (p.Target-p.From)*fraction
			}
		case "timer", "stopwatch":
			if !p.Running || p.TimedOut {
				continue
			}
			prevElapsed := p.Elapsed
			p.Elapsed += delta
			if n.Type == "timer" && p.Elapsed >= time.Duration(p.Duration*float64(time.Millisecond)) {
				p.Elapsed = time.Duration(p.Duration * float64(time.Millisecond))
				p.TimedOut = true
				if action := widgets.Str(n, "on_timeout", ""); action != "" {
					if err := ctx.Dispatch(core.OriginWidget, n.ID, action, map[string]any{"id": n.ID, "elapsed": float64(p.Elapsed / time.Millisecond)}); err != nil {
						p.TimedOut = false
						p.Elapsed = prevElapsed
						return err
					}
				}
			}
		}
		if n.Type == "timer" {
			if clock != Clock(n, time.Duration(p.Duration*float64(time.Millisecond))-p.Elapsed, true) {
				ctx.AnimationRevision++
			}
		} else if n.Type == "stopwatch" {
			if clock != Clock(n, p.Elapsed, false) {
				ctx.AnimationRevision++
			}
		} else if frame != p.Frame || percent != p.Percent || blink != p.CursorBlinked {
			ctx.AnimationRevision++
		}
	}
	return nil
}

func NeedsTick(ctx *widgets.Context) bool {
	if ctx.Root == nil {
		return false
	}
	for n := range widgets.VisibleNodes(ctx.Root) {
		switch n.Type {
		case "cursor":
			if !ctx.WindowUnfocused && widgets.Str(n, "mode", "blink") == "blink" {
				return true
			}
		case "input", "textarea":
			if !ctx.WindowUnfocused && ctx.Focus == n.ID && widgets.Str(n, "cursor_mode", "blink") == "blink" {
				return true
			}
		case "spinner", "timer", "stopwatch":
			p := EnsureState(ctx, n)
			if p.Running && !p.TimedOut {
				return true
			}
		case "progress":
			p := EnsureState(ctx, n)
			if p.Percent != p.Target {
				return true
			}
		}
	}
	return false
}

func Clock(n *widgets.Node, d time.Duration, countdown bool) string {
	if d < 0 {
		d = 0
	}
	subsecond := widgets.Flag(n, "subsecond") || (widgets.Num(n, "interval", 1000) > 0 && widgets.Num(n, "interval", 1000) < 1000)
	fmtType := widgets.Str(n, "format", "")
	if fmtType == "duration" || fmtType == "compact" {
		if d == 0 {
			return "0s"
		}
		if subsecond {
			return fmt.Sprintf("%.1fs", float64(d/time.Millisecond)/1000.0)
		}
		secs := int64(d / time.Second)
		if countdown && d%time.Second != 0 {
			secs++
		}
		return fmt.Sprintf("%ds", secs)
	}
	totalMillis := int64(d / time.Millisecond)
	seconds := totalMillis / 1000
	if countdown && !subsecond && totalMillis%1000 != 0 {
		seconds++
	}
	if subsecond {
		tenth := (totalMillis % 1000) / 100
		return fmt.Sprintf("%02d:%02d:%02d.%d", seconds/3600, (seconds/60)%60, seconds%60, tenth)
	}
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, (seconds/60)%60, seconds%60)
}

func Paint(ctx *widgets.Context, screen tcell.Screen, n *widgets.Node, st tcell.Style, cr, clip core.Rect) bool {
	switch n.Type {
	case "spinner", "progress", "paginator", "timer", "stopwatch", "help", "cursor":
	default:
		return false
	}
	p := EnsureState(ctx, n)
	switch n.Type {
	case "cursor":
		mode := widgets.Str(n, "mode", "blink")
		if mode == "hidden" || mode == "hide" || (mode == "blink" && p.CursorBlinked) {
			terminal.Put(screen, cr.X, cr.Y, " ", st, clip)
		} else {
			ch := widgets.Str(n, "char", "█")
			terminal.Put(screen, cr.X, cr.Y, ch, st.Reverse(true), clip)
		}
	case "spinner":
		a := Frames(n)
		terminal.Put(screen, cr.X, cr.Y, a[p.Frame%len(a)], st, clip)
	case "progress":
		label := ""
		if Bool(n, "show_percentage", true) {
			fmtStr := widgets.Str(n, "percent_format", " %3.0f%%")
			label = fmt.Sprintf(fmtStr, p.Percent*100)
		}
		width := max(0, cr.W-uniseg.StringWidth(label))
		filled := int(math.Round(float64(width) * p.Percent))
		colors, _ := Strings(n.Props["gradient"])
		for x := 0; x < width; x++ {
			glyph := widgets.Str(n, "empty", "░")
			style := st
			if x < filled {
				glyph = widgets.Str(n, "fill", "█")
				if len(colors) == 2 {
					a, b := tcell.GetColor(colors[0]), tcell.GetColor(colors[1])
					ar, ag, ab := a.RGB()
					br, bg, bb := b.RGB()
					f := float64(x) / float64(max(1, width-1))
					style = style.Foreground(tcell.NewRGBColor(int32(float64(ar)+(float64(br-ar)*f)), int32(float64(ag)+(float64(bg-ag)*f)), int32(float64(ab)+(float64(bb-ab)*f))))
				}
			}
			terminal.Put(screen, cr.X+x, cr.Y, glyph, style, clip)
		}
		terminal.Put(screen, cr.X+width, cr.Y, label, st, clip)
	case "paginator":
		pages := Pages(n)
		if widgets.Str(n, "mode", "numeric") == "dots" {
			viewport := cr.Intersect(clip)
			width := min(pages, max(0, viewport.W))
			start := max(0, min(p.Page-width/2, pages-width))
			for x := 0; x < width; x++ {
				glyph := widgets.Str(n, "inactive_dot", "○")
				if start+x == p.Page {
					glyph = widgets.Str(n, "active_dot", "●")
				}
				terminal.Put(screen, viewport.X+x, cr.Y, glyph, st, clip)
			}
		} else {
			terminal.Put(screen, cr.X, cr.Y, fmt.Sprintf("%d/%d", p.Page+1, pages), st, clip)
		}
	case "timer":
		stClock := st
		if ctx.Focus == n.ID {
			stClock = stClock.Underline(true).Bold(true)
		}
		remaining := time.Duration(p.Duration*float64(time.Millisecond)) - p.Elapsed
		if remaining < 0 {
			remaining = 0
		}
		terminal.Put(screen, cr.X, cr.Y, Clock(n, remaining, true), stClock, clip)
	case "stopwatch":
		stClock := st
		if ctx.Focus == n.ID {
			stClock = stClock.Underline(true).Bold(true)
		}
		terminal.Put(screen, cr.X, cr.Y, Clock(n, p.Elapsed, false), stClock, clip)
	case "help":
		bindings, _ := n.Props["keys"].([]any)
		x, y := cr.X, cr.Y
		for _, v := range bindings {
			b, ok := v.(map[string]any)
			if !ok {
				continue
			}
			if enabled, ok := b["enabled"].(bool); ok && !enabled {
				continue
			}
			keys, _ := Strings(b["keys"])
			if len(keys) == 0 {
				continue
			}
			help, _ := b["help"].(string)
			label := strings.Join(keys, "/") + " " + help
			if p.Full {
				terminal.Put(screen, cr.X, y, label, st, clip)
				y++
				if y >= cr.Y+cr.H {
					break
				}
			} else {
				if x > cr.X {
					sep := widgets.Str(n, "separator", " • ")
					terminal.Put(screen, x, y, sep, st, clip)
					x += uniseg.StringWidth(sep)
				}
				terminal.Put(screen, x, y, label, st, clip)
				x += uniseg.StringWidth(label)
				if x >= cr.X+cr.W {
					break
				}
			}
		}
	}
	return true
}

func HandleKey(ctx *widgets.Context, n *widgets.Node, e *tcell.EventKey) (bool, error) {
	if widgets.Flag(n, "disabled") {
		return false, nil
	}
	switch n.Type {
	case "paginator":
		p := EnsureState(ctx, n)
		old := p.Page
		switch e.Key() {
		case tcell.KeyLeft, tcell.KeyUp, tcell.KeyPgUp:
			p.Page--
		case tcell.KeyRight, tcell.KeyDown, tcell.KeyPgDn:
			p.Page++
		case tcell.KeyHome:
			p.Page = 0
		case tcell.KeyEnd:
			p.Page = Pages(n) - 1
		case tcell.KeyRune:
			switch e.Rune() {
			case 'h', 'k':
				p.Page--
			case 'l', 'j':
				p.Page++
			default:
				return false, nil
			}
		default:
			return false, nil
		}
		p.Page = max(0, min(p.Page, Pages(n)-1))
		if p.Page == old {
			return true, nil
		}
		if action := widgets.Str(n, "on_change", ""); action != "" {
			err := ctx.Dispatch(core.OriginWidget, n.ID, action, map[string]any{"id": n.ID, "page": p.Page, "per_page": widgets.Num(n, "per_page", 1), "total": widgets.Num(n, "total", 0)})
			if err != nil {
				p.Page = old
			}
			return true, err
		}
		return true, nil
	case "timer", "stopwatch":
		p := EnsureState(ctx, n)
		old := *p
		oldProp, hadProp := n.Props["running"]
		restoreRunning := func() {
			*p = old
			if n.Props != nil {
				if hadProp {
					n.Props["running"] = oldProp
				} else {
					delete(n.Props, "running")
				}
			}
		}
		switch {
		case e.Key() == tcell.KeyEnter || (e.Key() == tcell.KeyRune && e.Rune() == ' '):
			if p.TimedOut {
				p.Elapsed = 0
				p.TimedOut = false
				p.Running = true
			} else {
				p.Running = !p.Running
			}
			p.Last = time.Time{}
			p.Initialized = false
			p.RunningProp = p.Running
			if n.Props != nil {
				n.Props["running"] = p.Running
			}
			if action := widgets.Str(n, "on_change", ""); action != "" {
				if err := ctx.Dispatch(core.OriginWidget, n.ID, action, map[string]any{"id": n.ID, "running": p.Running, "elapsed": float64(p.Elapsed / time.Millisecond)}); err != nil {
					restoreRunning()
					return true, err
				}
			}
			return true, nil
		case e.Key() == tcell.KeyRune && (e.Rune() == 'r' || e.Rune() == 'R'):
			p.Elapsed = 0
			p.TimedOut = false
			p.Last = time.Time{}
			p.Initialized = false
			p.Running = Bool(n, "running", true)
			p.RunningProp = p.Running
			if n.Props != nil {
				n.Props["running"] = p.Running
			}
			if action := widgets.Str(n, "on_change", ""); action != "" {
				if err := ctx.Dispatch(core.OriginWidget, n.ID, action, map[string]any{"id": n.ID, "running": p.Running, "elapsed": float64(p.Elapsed / time.Millisecond)}); err != nil {
					restoreRunning()
					return true, err
				}
			}
			return true, nil
		default:
			return false, nil
		}
	case "help":
		if e.Key() == tcell.KeyRune && e.Rune() == '?' {
			p := EnsureState(ctx, n)
			p.Full = !p.Full
			p.FullProp = p.Full
			if n.Props != nil {
				n.Props["full"] = p.Full
			}
			ctx.LayoutDirty = true
			return true, nil
		}
	}
	return false, nil
}

func HandleBindingKey(ctx *widgets.Context, scope *widgets.Node, e *tcell.EventKey) (bool, error) {
	if scope == nil || e == nil {
		return false, nil
	}
	for n := range widgets.VisibleNodes(scope) {
		if n.Type != "help" || widgets.Flag(n, "disabled") {
			continue
		}
		bindings, _ := n.Props["keys"].([]any)
		for _, v := range bindings {
			b, ok := v.(map[string]any)
			if !ok {
				continue
			}
			if enabled, ok := b["enabled"].(bool); ok && !enabled {
				continue
			}
			action, _ := b["action"].(string)
			if action == "" {
				continue
			}
			keys, _ := Strings(b["keys"])
			for _, key := range keys {
				if terminal.KeyMatches(key, e) {
					return true, ctx.Dispatch(core.OriginHelp, n.ID, action, map[string]any{"id": n.ID, "key": e.Name(), "focus": ctx.Focus})
				}
			}
		}
	}
	return false, nil
}
