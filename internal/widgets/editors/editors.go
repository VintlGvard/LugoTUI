package editors

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"sync"
	"unicode"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

var ErrInputLimit = errors.New("input exceeds 1 MiB")

func Validate(n *widgets.Node) error {
	if n.Type != "input" && n.Type != "textarea" {
		for _, key := range []string{"placeholder", "prompt", "echo", "echo_character", "validation_pattern", "validation_error", "char_limit", "suggestions", "show_suggestions", "line_numbers", "cursor_mode", "cursor_char", "cursor_blink_speed"} {
			if _, ok := n.Props[key]; ok {
				return fmt.Errorf("%s requires input or textarea", key)
			}
		}
		return nil
	}
	for _, key := range []string{"placeholder", "prompt", "echo", "echo_character", "validation_pattern", "validation_error", "cursor_mode", "cursor_char"} {
		if v, ok := n.Props[key]; ok {
			if _, ok := v.(string); !ok {
				return fmt.Errorf("%s must be a string", key)
			}
		}
	}
	if v, ok := n.Props["cursor_mode"]; ok {
		switch v.(string) {
		case "blink", "static", "hidden", "hide":
		default:
			return fmt.Errorf("cursor_mode must be blink, static, or hidden")
		}
	}
	if v, ok := n.Props["cursor_char"]; ok {
		g := text.Graphemes(v.(string))
		if len(g) > 1 || strings.ContainsAny(v.(string), "\r\n\t") {
			return fmt.Errorf("cursor_char must be at most one grapheme")
		}
	}
	if v, ok := n.Props["cursor_blink_speed"]; ok {
		x, ok := core.FloatVal(v)
		if !ok || math.IsNaN(x) || math.IsInf(x, 0) || x < 1 || x > core.MaxText {
			return fmt.Errorf("cursor_blink_speed must be a positive number")
		}
	}
	switch widgets.Str(n, "echo", "normal") {
	case "normal", "password", "none":
	default:
		return fmt.Errorf("echo must be normal, password, or none")
	}
	if v, ok := n.Props["echo_character"]; ok {
		g := text.Graphemes(v.(string))
		if len(g) != 1 || text.TextWidth(g[0]) < 1 || strings.ContainsAny(g[0], "\r\n\t") {
			return fmt.Errorf("echo_character must be one visible grapheme")
		}
	}
	for _, key := range []string{"show_suggestions", "line_numbers"} {
		if v, ok := n.Props[key]; ok {
			if _, ok := v.(bool); !ok {
				return fmt.Errorf("%s must be a boolean", key)
			}
		}
	}
	if v, ok := n.Props["char_limit"]; ok {
		x, ok := core.FloatVal(v)
		if !ok || math.IsNaN(x) || math.IsInf(x, 0) || x < 0 || x > core.MaxText || x != math.Trunc(x) {
			return fmt.Errorf("char_limit must be an integer between 0 and %d", core.MaxText)
		}
	}
	if _, err := regexp.Compile(widgets.Str(n, "validation_pattern", "")); err != nil {
		return fmt.Errorf("validation_pattern: %w", err)
	}
	if v, ok := n.Props["suggestions"]; ok {
		total := 0
		check := func(s string) error {
			if strings.ContainsAny(s, "\r\n") {
				return fmt.Errorf("suggestions must be single-line strings")
			}
			total += len(s)
			if total > core.MaxText {
				return fmt.Errorf("suggestions exceed 1 MiB")
			}
			return nil
		}
		switch a := v.(type) {
		case []string:
			if len(a) > core.MaxNodes {
				return fmt.Errorf("suggestions exceed %d entries", core.MaxNodes)
			}
			for _, s := range a {
				if err := check(s); err != nil {
					return err
				}
			}
		case []any:
			if len(a) > core.MaxNodes {
				return fmt.Errorf("suggestions exceed %d entries", core.MaxNodes)
			}
			for _, v := range a {
				s, ok := v.(string)
				if !ok {
					return fmt.Errorf("suggestions must be single-line strings")
				}
				if err := check(s); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("suggestions must be an array of strings")
		}
	}
	return nil
}

var (
	compiledRegexMu    sync.RWMutex
	compiledRegexCache = map[string]*regexp.Regexp{}
)

const maxCompiledRegexCache = 256

func Validation(n *widgets.Node, value string) string {
	pattern := widgets.Str(n, "validation_pattern", "")
	if pattern == "" {
		return ""
	}
	compiledRegexMu.RLock()
	re := compiledRegexCache[pattern]
	compiledRegexMu.RUnlock()
	if re == nil {
		var err error
		re, err = regexp.Compile(pattern)
		if err != nil {
			return err.Error()
		}
		compiledRegexMu.Lock()
		if len(compiledRegexCache) >= maxCompiledRegexCache {
			clear(compiledRegexCache)
		}
		compiledRegexCache[pattern] = re
		compiledRegexMu.Unlock()
	}
	if re.MatchString(value) {
		return ""
	}
	return widgets.Str(n, "validation_error", "value does not match validation_pattern")
}

func Graphemes(n *widgets.Node, s *state.WidgetState) []string {
	g := text.Graphemes(s.Value)
	echo := widgets.Str(n, "echo", "normal")
	if echo == "normal" {
		return g
	}
	mask := widgets.Str(n, "echo_character", "*")
	if echo == "none" {
		mask = ""
	}
	for i := range g {
		if g[i] != "\n" || n.Type != "textarea" {
			g[i] = mask
		}
	}
	return g
}

func Display(n *widgets.Node, s *state.WidgetState) string {
	if s.Value == "" {
		return widgets.Str(n, "placeholder", "")
	}
	return strings.Join(Graphemes(n, s), "")
}

func Prompt(n *widgets.Node) string { return widgets.Str(n, "prompt", "") }

func Suggestions(n *widgets.Node, s *state.WidgetState) []string {
	if n.Type != "input" || widgets.Str(n, "echo", "normal") != "normal" || s.Value == "" {
		return nil
	}
	if v, ok := n.Props["show_suggestions"].(bool); ok && !v {
		return nil
	}
	var values []string
	switch a := n.Props["suggestions"].(type) {
	case []string:
		values = a
	case []any:
		for _, v := range a {
			if txt, ok := v.(string); ok {
				values = append(values, txt)
			}
		}
	}
	if len(values) == 0 {
		return nil
	}
	var out []string
	prefix := len(text.Graphemes(s.Value))
	for _, v := range values {
		if strings.HasPrefix(v, s.Value) && v != s.Value {
			gs := text.Graphemes(v)
			if prefix <= len(gs) && strings.Join(gs[:prefix], "") == s.Value {
				out = append(out, v)
			}
		}
	}
	return out
}

func Suggestion(n *widgets.Node, s *state.WidgetState) string {
	matches := Suggestions(n, s)
	if len(matches) == 0 || s.Cursor != len(text.Graphemes(s.Value)) || (s.Anchor >= 0 && s.Anchor != s.Cursor) {
		return ""
	}
	index := ((s.Selected % len(matches)) + len(matches)) % len(matches)
	return strings.TrimPrefix(matches[index], s.Value)
}

func Insert(n *widgets.Node, s *state.WidgetState, val string) (bool, error) {
	g := text.Graphemes(s.Value)
	a, b := max(0, min(s.Cursor, len(g))), max(0, min(s.Cursor, len(g)))
	if s.Anchor >= 0 {
		a = min(a, min(s.Anchor, len(g)))
		b = max(b, min(s.Anchor, len(g)))
	}
	candidate := strings.Join(g[:a], "") + val + strings.Join(g[b:], "")
	if limit := int(widgets.Num(n, "char_limit", 0)); limit > 0 && len(text.Graphemes(candidate)) > limit {
		remaining := max(0, limit-(len(g)-(b-a)))
		insert := text.Graphemes(val)
		if len(insert) > remaining {
			val = strings.Join(insert[:remaining], "")
		}
		if val == "" {
			return false, nil
		}
	}
	value := strings.Join(g[:a], "") + val + strings.Join(g[b:], "")
	if len(value) > core.MaxText {
		return false, ErrInputLimit
	}
	if value == s.Value {
		return false, nil
	}
	state.SaveEdit(s)
	s.Cursor = a
	s.Anchor = b
	state.ReplaceSelection(s, val)
	s.Cursor = min(len(text.Graphemes(strings.Join(g[:a], "")+val)), len(text.Graphemes(s.Value)))
	s.Selected = 0
	return true, nil
}

func Word(g []string, cursor, direction int) int {
	space := func(i int) bool {
		for _, r := range g[i] {
			return unicode.IsSpace(r)
		}
		return false
	}
	if direction < 0 {
		for cursor > 0 && space(cursor-1) {
			cursor--
		}
		for cursor > 0 && !space(cursor-1) {
			cursor--
		}
	} else {
		for cursor < len(g) && space(cursor) {
			cursor++
		}
		for cursor < len(g) && !space(cursor) {
			cursor++
		}
	}
	return cursor
}

func HandleKey(ctx *widgets.Context, n *widgets.Node, e *tcell.EventKey) (bool, error) {
	if n == nil || widgets.Flag(n, "disabled") || (n.Type != "input" && n.Type != "textarea") {
		return false, nil
	}
	s := ctx.State[n.ID]
	if s == nil {
		return false, nil
	}
	g := text.Graphemes(s.Value)
	s.Cursor = max(0, min(s.Cursor, len(g)))
	old := s.Cursor
	alt := e.Modifiers()&tcell.ModAlt != 0
	ctrl := e.Modifiers()&tcell.ModCtrl != 0
	shift := e.Modifiers()&tcell.ModShift != 0
	meta := e.Modifiers()&(tcell.ModMeta|tcell.ModHyper) != 0
	key := e.Key()
	if (key == tcell.KeyTab && !ctrl && !alt && !meta) || (key == tcell.KeyRight && !ctrl && !alt && !shift && !meta) {
		if suggestion := Suggestion(n, s); suggestion != "" {
			changed, err := Insert(n, s, suggestion)
			if err != nil || !changed {
				return true, err
			}
			return true, ctx.Changed(n, s)
		}
	}
	if key == tcell.KeyCtrlN || key == tcell.KeyCtrlP {
		matches := Suggestions(n, s)
		if len(matches) == 0 {
			return false, nil
		}
		direction := 1
		if key == tcell.KeyCtrlP {
			direction = -1
		}
		s.Selected = (s.Selected + direction + len(matches)) % len(matches)
		return true, nil
	}
	target := -1
	deleting := false
	switch {
	case (key == tcell.KeyLeft && (ctrl || alt)) || (key == tcell.KeyRune && alt && e.Rune() == 'b'):
		target = Word(g, old, -1)
	case (key == tcell.KeyRight && (ctrl || alt)) || (key == tcell.KeyRune && alt && e.Rune() == 'f'):
		target = Word(g, old, 1)
	case key == tcell.KeyCtrlB:
		target = max(0, old-1)
	case key == tcell.KeyCtrlF:
		target = min(len(g), old+1)
	case key == tcell.KeyCtrlD:
		target = min(len(g), old+1)
		deleting = true
	case key == tcell.KeyCtrlE:
		target = old
		for target < len(g) && g[target] != "\n" {
			target++
		}
	case key == tcell.KeyHome && ctrl:
		target = 0
	case key == tcell.KeyEnd && ctrl:
		target = len(g)
	case key == tcell.KeyCtrlW || ((key == tcell.KeyBackspace || key == tcell.KeyBackspace2) && (alt || ctrl)):
		target = Word(g, old, -1)
		deleting = true
	case (key == tcell.KeyDelete && (alt || ctrl)) || (key == tcell.KeyRune && alt && e.Rune() == 'd'):
		target = Word(g, old, 1)
		deleting = true
	case key == tcell.KeyCtrlU:
		target = old
		for target > 0 && g[target-1] != "\n" {
			target--
		}
		deleting = true
	case key == tcell.KeyCtrlK:
		target = old
		for target < len(g) && g[target] != "\n" {
			target++
		}
		if target == old && target < len(g) {
			target++
		}
		deleting = true
	case key == tcell.KeyRune && !alt && !ctrl && !meta:
		if unicode.IsControl(e.Rune()) {
			return true, nil
		}
		changed, err := Insert(n, s, string(e.Rune()))
		if err != nil || !changed {
			return true, err
		}
		return true, ctx.Changed(n, s)
	case key == tcell.KeyEnter && n.Type == "textarea" && !ctrl && !meta:
		changed, err := Insert(n, s, "\n")
		if err != nil || !changed {
			return true, err
		}
		return true, ctx.Changed(n, s)
	default:
		return false, nil
	}
	if deleting {
		if s.Anchor < 0 || s.Anchor == old {
			s.Anchor = target
		}
		if s.Anchor == old {
			s.Anchor = -1
			return true, nil
		}
		state.SaveEdit(s)
		state.ReplaceSelection(s, "")
		s.Selected = 0
		return true, ctx.Changed(n, s)
	}
	s.Cursor = target
	if shift {
		if s.Anchor < 0 {
			s.Anchor = old
		}
	} else {
		s.Anchor = -1
	}
	return true, nil
}

func LinePrefix(n *widgets.Node, value string, line int) string {
	prefix := Prompt(n)
	if n.Type == "textarea" && widgets.Flag(n, "line_numbers") {
		digits := len(fmt.Sprint(strings.Count(value, "\n") + 1))
		if line > 0 {
			prefix += fmt.Sprintf("%*d ", digits, line)
		} else {
			prefix += strings.Repeat(" ", digits+1)
		}
	}
	return prefix
}

func PrefixWidth(n *widgets.Node, value string) int {
	return text.TextWidth(LinePrefix(n, value, 1))
}

func Rect(n *widgets.Node, s *state.WidgetState) core.Rect {
	cr := widgets.ContentRect(n)
	width := min(cr.W, PrefixWidth(n, s.Value))
	cr.X += width
	cr.W -= width
	return cr
}

func Index(n *widgets.Node, s *state.WidgetState, width int) ([]string, [][2]int) {
	if widgets.Str(n, "echo", "normal") == "normal" {
		return s.EditorIndex(max(1, width), n.Type == "textarea")
	}
	g := Graphemes(n, s)
	return g, state.EditorPositions(g, max(1, width), n.Type == "textarea")
}

func CursorScroll(n *widgets.Node, viewport core.Rect, pos [2]int, scroll int) int {
	cursor, size := pos[1], viewport.H
	if n.Type == "input" {
		cursor, size = pos[0], viewport.W
	}
	if cursor < scroll {
		return cursor
	}
	if cursor >= scroll+size {
		return max(0, cursor-size+1)
	}
	return scroll
}
