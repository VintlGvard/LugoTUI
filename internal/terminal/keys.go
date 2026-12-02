package terminal

import (
	"strings"

	"github.com/gdamore/tcell/v2"
)

func KeyAlias(s string) tcell.Key {
	switch strings.ToLower(s) {
	case "enter", "return":
		return tcell.KeyEnter
	case "esc", "escape":
		return tcell.KeyEscape
	case "tab":
		return tcell.KeyTab
	case "backspace":
		return tcell.KeyBackspace2
	case "up":
		return tcell.KeyUp
	case "down":
		return tcell.KeyDown
	case "left":
		return tcell.KeyLeft
	case "right":
		return tcell.KeyRight
	case "home":
		return tcell.KeyHome
	case "end":
		return tcell.KeyEnd
	case "pgup":
		return tcell.KeyPgUp
	case "pgdown":
		return tcell.KeyPgDn
	case "delete":
		return tcell.KeyDelete
	case "insert":
		return tcell.KeyInsert
	default:
		return tcell.KeyRune
	}
}

func KeyMatches(pattern string, e *tcell.EventKey) bool {
	name := e.Name()
	if pattern == name || (strings.ContainsRune(name, '-') && pattern == strings.ReplaceAll(name, "-", "+")) {
		return true
	}
	if e.Key() == tcell.KeyRune && e.Modifiers()&tcell.ModAlt != 0 && e.Modifiers()&(tcell.ModCtrl|tcell.ModMeta) == 0 {
		p := strings.ReplaceAll(pattern, "-", "+")
		lower := strings.ToLower(p)
		rest := ""
		matchedMod := false
		if strings.HasPrefix(lower, "alt+shift+") && e.Modifiers()&tcell.ModShift != 0 {
			rest = p[10:]
			matchedMod = true
		} else if strings.HasPrefix(lower, "alt+") && e.Modifiers()&tcell.ModShift == 0 {
			rest = p[4:]
			matchedMod = true
		}
		if matchedMod {
			r := e.Rune()
			if rest == string(r) || strings.EqualFold(rest, string(r)) || (strings.EqualFold(rest, "space") && r == ' ') {
				return true
			}
		}
	}
	if e.Key() == tcell.KeyRune && (e.Modifiers() == tcell.ModNone || e.Modifiers() == tcell.ModShift) {
		r := e.Rune()
		if (pattern == "Space" || pattern == "space") && r == ' ' {
			return true
		}
		if len(pattern) == 1 && pattern[0] == byte(r) && r < 128 {
			return true
		}
		if pattern == string(r) {
			return true
		}
	}
	if e.Modifiers() == tcell.ModNone {
		if k := KeyAlias(pattern); k != tcell.KeyRune && k == e.Key() {
			return true
		}
	}
	return e.Key() != tcell.KeyRune && strings.EqualFold(strings.ReplaceAll(pattern, "+", "-"), strings.ReplaceAll(name, "+", "-"))
}
