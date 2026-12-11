package primitives

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

var Spinners = map[string][]string{
	"line":      {"|", "/", "-", "\\"},
	"dot":       {"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"},
	"mini_dot":  {"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
	"jump":      {"⢄", "⢂", "⢁", "⡁", "⡈", "⡐", "⡠"},
	"pulse":     {"█", "▓", "▒", "░"},
	"points":    {"∙∙∙", "●∙∙", "∙●∙", "∙∙●"},
	"globe":     {"🌍", "🌎", "🌏"},
	"moon":      {"🌑", "🌒", "🌓", "🌔", "🌕", "🌖", "🌗", "🌘"},
	"monkey":    {"🙈", "🙉", "🙊"},
	"meter":     {"▱▱▱", "▰▱▱", "▰▰▱", "▰▰▰", "▰▰▱", "▰▱▱", "▱▱▱"},
	"hamburger": {"☱", "☲", "☴", "☲"},
	"ellipsis":  {"", ".", "..", "..."},
}

var SpinnerFPS = map[string]int{
	"line":      100,
	"dot":       100,
	"mini_dot":  83,
	"jump":      100,
	"pulse":     125,
	"points":    143,
	"globe":     250,
	"moon":      125,
	"monkey":    333,
	"meter":     143,
	"hamburger": 333,
	"ellipsis":  333,
}

func Interval(n *widgets.Node) time.Duration {
	if v, ok := core.FloatVal(n.Props["interval"]); ok && v > 0 {
		return time.Duration(v) * time.Millisecond
	}
	preset := widgets.Str(n, "preset", "line")
	if fps, ok := SpinnerFPS[preset]; ok {
		return time.Duration(fps) * time.Millisecond
	}
	return 100 * time.Millisecond
}

func Bool(n *widgets.Node, key string, fallback bool) bool {
	v, ok := n.Props[key].(bool)
	if !ok {
		return fallback
	}
	return v
}

func Strings(v any) ([]string, bool) {
	if a, ok := v.([]string); ok {
		return a, true
	}
	a, ok := v.([]any)
	if !ok {
		return nil, false
	}
	out := make([]string, len(a))
	for i, v := range a {
		var ok bool
		out[i], ok = v.(string)
		if !ok {
			return nil, false
		}
	}
	return out, true
}

func ValidatePercentFormat(s string) error {
	if len(s) > 64 || strings.ContainsAny(s, "\r\n\t") {
		return fmt.Errorf("percent_format exceeds 64 bytes or contains control characters")
	}
	verbs := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			continue
		}
		i++
		if i >= len(s) {
			return fmt.Errorf("incomplete percent_format verb")
		}
		if s[i] == '%' {
			continue
		}
		verbs++
		if verbs > 1 {
			return fmt.Errorf("percent_format allows at most one format verb")
		}
		for i < len(s) && strings.ContainsRune("-+#0 ", rune(s[i])) {
			i++
		}
		width := 0
		widthDigits := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			widthDigits++
			if widthDigits > 2 {
				return fmt.Errorf("percent_format width exceeds 32")
			}
			width = width*10 + int(s[i]-'0')
			i++
		}
		if width > 32 {
			return fmt.Errorf("percent_format width exceeds 32")
		}
		if i < len(s) && s[i] == '.' {
			i++
			prec := 0
			precDigits := 0
			for i < len(s) && s[i] >= '0' && s[i] <= '9' {
				precDigits++
				if precDigits > 2 {
					return fmt.Errorf("percent_format precision exceeds 32")
				}
				prec = prec*10 + int(s[i]-'0')
				i++
			}
			if prec > 32 {
				return fmt.Errorf("percent_format precision exceeds 32")
			}
		}
		if i >= len(s) || !strings.ContainsRune("fFgGeEv", rune(s[i])) {
			return fmt.Errorf("unsupported percent_format verb")
		}
	}
	return nil
}

func Validate(n *widgets.Node) error {
	allowed := map[string]string{
		"cursor":    " mode blink_speed char cursor_style ",
		"input":     " cursor_style ",
		"textarea":  " cursor_style ",
		"spinner":   " frames preset interval running ",
		"progress":  " percent animated duration gradient show_percentage fill empty percent_format ",
		"paginator": " page per_page total mode active_dot inactive_dot on_change ",
		"timer":     " duration running reset_key on_timeout interval format subsecond ",
		"stopwatch": " running reset_key interval format subsecond ",
		"help":      " keys full separator ",
	}
	specialized := " frames preset interval running percent animated duration gradient show_percentage fill empty percent_format page per_page total mode active_dot inactive_dot reset_key on_timeout keys full separator blink_speed char cursor_style format subsecond "
	palette := widgets.IsPaletteList(n)
	for key := range n.Props {
		if palette && key == "keys" {
			continue
		}
		if strings.Contains(specialized, " "+key+" ") && !strings.Contains(allowed[n.Type], " "+key+" ") {
			return &core.NodeError{NodeID: n.ID, NodeType: n.Type, NodeRef: n, Property: key, Err: fmt.Errorf("property unsupported by %s", n.Type)}
		}
	}
	switch n.Type {
	case "spinner", "progress", "paginator", "timer", "stopwatch", "help", "cursor":
	default:
		if !palette {
			return nil
		}
	}
	fail := func(k, msg string) error {
		return &core.NodeError{NodeID: n.ID, NodeType: n.Type, NodeRef: n, Property: k, Err: fmt.Errorf("%s", msg)}
	}
	numeric := map[string][2]float64{}
	switch n.Type {
	case "cursor":
		numeric["blink_speed"] = [2]float64{1, 86400000}
	case "spinner":
		numeric["interval"] = [2]float64{1, 86400000}
	case "progress":
		numeric["percent"] = [2]float64{0, 1}
		numeric["duration"] = [2]float64{0, 86400000}
	case "paginator":
		numeric["page"] = [2]float64{0, 1e9}
		numeric["per_page"] = [2]float64{1, 1e9}
		numeric["total"] = [2]float64{0, 1e9}
	case "timer":
		numeric["duration"] = [2]float64{0, 86400000000}
		numeric["reset_key"] = [2]float64{-1e15, 1e15}
		numeric["interval"] = [2]float64{1, 86400000}
	case "stopwatch":
		numeric["reset_key"] = [2]float64{-1e15, 1e15}
		numeric["interval"] = [2]float64{1, 86400000}
	}
	for k, bounds := range numeric {
		if v, exists := n.Props[k]; exists {
			f, ok := core.FloatVal(v)
			if !ok || !core.Finite(f) || f < bounds[0] || f > bounds[1] {
				return fail(k, "number outside supported range")
			}
			if n.Type == "paginator" && f != math.Trunc(f) {
				return fail(k, "must be an integer")
			}
		}
	}
	for _, k := range []string{"running", "animated", "show_percentage", "full"} {
		if v, ok := n.Props[k]; ok {
			if _, ok := v.(bool); !ok {
				return fail(k, "must be boolean")
			}
		}
	}
	for _, k := range []string{"fill", "empty", "active_dot", "inactive_dot"} {
		if v, ok := n.Props[k]; ok {
			s, ok := v.(string)
			if !ok || len(text.Graphemes(s)) != 1 || uniseg.StringWidth(s) != 1 || strings.ContainsAny(s, "\r\n\t") {
				return fail(k, "must be one single-cell grapheme")
			}
		}
	}
	if n.Type == "spinner" {
		if v, exists := n.Props["preset"]; exists {
			s, ok := v.(string)
			if !ok || Spinners[s] == nil {
				return fail("preset", "unknown spinner preset")
			}
		}
		if v, exists := n.Props["frames"]; exists {
			a, ok := Strings(v)
			if !ok || len(a) == 0 || len(a) > 256 {
				return fail("frames", "requires 1..256 strings")
			}
			for _, frame := range a {
				if !utf8.ValidString(frame) || utf8.RuneCountInString(frame) > 128 || strings.ContainsAny(frame, "\r\n\t") {
					return fail("frames", "frames must be valid single-line strings of at most 128 runes")
				}
			}
		}
	}
	if n.Type == "progress" {
		if v, exists := n.Props["percent_format"]; exists {
			s, ok := v.(string)
			if !ok {
				return fail("percent_format", "must be a string")
			}
			if err := ValidatePercentFormat(s); err != nil {
				return fail("percent_format", err.Error())
			}
		}
		if v, exists := n.Props["gradient"]; exists {
			a, ok := Strings(v)
			if !ok || len(a) != 2 {
				return fail("gradient", "requires two color strings")
			}
			for _, c := range a {
				if !tcell.GetColor(c).Valid() {
					return fail("gradient", "invalid color")
				}
			}
		}
	}
	if n.Type == "cursor" {
		if v, exists := n.Props["mode"]; exists && v != "blink" && v != "static" && v != "hidden" && v != "hide" {
			return fail("mode", "expected blink, static, or hidden")
		}
		if v, exists := n.Props["char"]; exists {
			s, ok := v.(string)
			if !ok || (len(text.Graphemes(s)) > 1) || strings.ContainsAny(s, "\r\n\t") {
				return fail("char", "must be at most one grapheme")
			}
		}
		if v, exists := n.Props["cursor_style"]; exists {
			var cs string
			switch x := v.(type) {
			case core.CursorStyle:
				cs = string(x)
			case string:
				cs = x
			default:
				return fail("cursor_style", "must be string")
			}
			if cs != "" && !core.ValidCursorStyle(cs) {
				return fail("cursor_style", "invalid cursor_style")
			}
		}
	}
	if n.Type == "paginator" {
		if v, exists := n.Props["mode"]; exists && v != "numeric" && v != "dots" {
			return fail("mode", "expected numeric or dots")
		}
	}
	if n.Type == "timer" || n.Type == "stopwatch" {
		if v, exists := n.Props["format"]; exists {
			s, ok := v.(string)
			if !ok || (s != "clock" && s != "duration" && s != "compact") {
				return fail("format", "expected clock, duration, or compact")
			}
		}
		if v, exists := n.Props["subsecond"]; exists {
			if _, ok := v.(bool); !ok {
				return fail("subsecond", "expected boolean")
			}
		}
	}
	if n.Type == "help" || palette {
		if v, exists := n.Props["separator"]; exists {
			s, ok := v.(string)
			if !ok || len(s) > 128 || strings.ContainsAny(s, "\r\n\t") {
				return fail("separator", "requires single-line string of at most 128 bytes")
			}
		}
		if v, exists := n.Props["keys"]; exists {
			a, ok := v.([]any)
			if !ok || len(a) > 256 {
				return fail("keys", "requires at most 256 key bindings")
			}
			for _, v := range a {
				b, ok := v.(map[string]any)
				if !ok {
					return fail("keys", "binding must be a table")
				}
				keys, ok := Strings(b["keys"])
				if !ok && (!palette || b["keys"] != nil) || !palette && len(keys) == 0 || len(keys) > 32 {
					return fail("keys", "binding requires 1..32 keys")
				}
				for _, k := range keys {
					if len(k) == 0 || len(k) > 128 || strings.ContainsAny(k, "\r\n\t") {
						return fail("keys", "invalid key")
					}
				}
				for _, k := range []string{"help", "action"} {
					if v, exists := b[k]; exists {
						s, ok := v.(string)
						if !ok || len(s) > 4096 || strings.ContainsAny(s, "\r\n\t") {
							return fail("keys", "invalid binding "+k)
						}
					}
				}
				if v, exists := b["category"]; exists {
					s, ok := v.(string)
					if !ok || len(s) > 128 || strings.ContainsAny(s, "\r\n\t") {
						return fail("keys", "invalid binding category")
					}
				}
				if v, exists := b["enabled"]; exists {
					if _, ok := v.(bool); !ok {
						return fail("keys", "enabled must be boolean")
					}
				}
			}
		}
	}
	return nil
}

func EnsureState(ctx *widgets.Context, n *widgets.Node) *state.PrimitiveState {
	if ctx.State == nil {
		ctx.State = map[string]*state.WidgetState{}
	}
	if ctx.State[n.ID] == nil {
		ctx.State[n.ID] = &state.WidgetState{Anchor: -1}
	}
	w := ctx.State[n.ID]
	running := Bool(n, "running", true)
	duration, reset := widgets.Num(n, "duration", 0), widgets.Num(n, "reset_key", 0)
	if w.Primitive == nil {
		w.Primitive = &state.PrimitiveState{
			Duration:    duration,
			ResetKey:    reset,
			Running:     running,
			RunningProp: running,
			Page:        int(widgets.Num(n, "page", 0)),
			PageProp:    widgets.Num(n, "page", 0),
			Full:        widgets.Flag(n, "full"),
			FullProp:    widgets.Flag(n, "full"),
		}
	}
	p := w.Primitive
	if duration != p.Duration || reset != p.ResetKey {
		p.Duration, p.ResetKey = duration, reset
		if n.Type == "timer" || n.Type == "stopwatch" {
			p.Elapsed = 0
			p.TimedOut = false
			p.Last = time.Time{}
			p.Initialized = false
			p.Running = running
		}
	}
	if running != p.RunningProp {
		p.RunningProp = running
		p.Running = running
		if (n.Type == "timer" || n.Type == "stopwatch") && p.TimedOut && running {
			p.TimedOut = false
			p.Elapsed = 0
		}
		p.Last = time.Time{}
		p.Initialized = false
	}
	if page := widgets.Num(n, "page", 0); page != p.PageProp {
		p.PageProp = page
		p.Page = int(page)
	}
	if full := widgets.Flag(n, "full"); full != p.FullProp {
		p.FullProp = full
		p.Full = full
	}
	target := widgets.Num(n, "percent", 0)
	if target != p.Target {
		p.From = p.Percent
		p.Target = target
		p.ProgressElapsed = 0
	}
	if !Bool(n, "animated", true) || widgets.Num(n, "duration", 250) == 0 {
		p.Percent = p.Target
	}
	if n.Type == "paginator" {
		p.Page = max(0, min(p.Page, Pages(n)-1))
	}
	if !p.Initialized && ctx.Clock != nil {
		p.Last = ctx.Clock.Now()
		p.Initialized = true
	}
	return p
}

func Pages(n *widgets.Node) int {
	return max(1, int(math.Ceil(widgets.Num(n, "total", 0)/widgets.Num(n, "per_page", 1))))
}

func Frames(n *widgets.Node) []string {
	if a, ok := Strings(n.Props["frames"]); ok && len(a) > 0 {
		return a
	}
	if a := Spinners[widgets.Str(n, "preset", "dot")]; len(a) > 0 {
		return a
	}
	return Spinners["dot"]
}

func Text(n *widgets.Node) string {
	switch n.Type {
	case "spinner":
		widest := ""
		for _, frame := range Frames(n) {
			if uniseg.StringWidth(frame) > uniseg.StringWidth(widest) {
				widest = frame
			}
		}
		return widest
	case "progress":
		return "██████████ 100%"
	case "paginator":
		if widgets.Str(n, "mode", "numeric") == "dots" {
			return strings.Repeat("○", min(Pages(n), 256))
		}
		return fmt.Sprintf("%d/%d", Pages(n), Pages(n))
	case "timer", "stopwatch":
		if widgets.Flag(n, "subsecond") || (widgets.Num(n, "interval", 1000) > 0 && widgets.Num(n, "interval", 1000) < 1000) {
			return "00:00:00.0"
		}
		return "00:00:00"
	case "help":
		a, _ := n.Props["keys"].([]any)
		lines := []string{}
		for _, v := range a {
			b, ok := v.(map[string]any)
			if !ok {
				continue
			}
			if enabled, ok := b["enabled"].(bool); ok && !enabled {
				continue
			}
			keys, _ := Strings(b["keys"])
			help, _ := b["help"].(string)
			lines = append(lines, strings.Join(keys, "/")+" "+help)
		}
		sep := widgets.Str(n, "separator", " • ")
		if widgets.Flag(n, "full") {
			sep = "\n"
		}
		return strings.Join(lines, sep)
	}
	return ""
}
