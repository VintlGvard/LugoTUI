package terminal

import (
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
)

type KeySpec struct {
	raw          string
	key          tcell.Key
	ctrlKey      tcell.Key
	runeVal      rune
	runeLower    rune
	mod          tcell.ModMask
	isRune       bool
	hasCtrlAlias bool
	isBacktab    bool
	valid        bool
}

var keyNameMap = sync.OnceValue(func() map[string]tcell.Key {
	m := make(map[string]tcell.Key, len(tcell.KeyNames)+16)
	for k, name := range tcell.KeyNames {
		if k >= tcell.KeyCtrlSpace && k <= tcell.KeyCtrlUnderscore {
			continue
		}
		m[strings.ToLower(name)] = k
	}
	m["return"] = tcell.KeyEnter
	m["escape"] = tcell.KeyEsc
	m["pgdown"] = tcell.KeyPgDn
	return m
})

func lookupNamedKey(name string) (tcell.Key, bool) {
	if len(name) == 0 || len(name) > 24 {
		return 0, false
	}
	var buf [24]byte
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		buf[i] = c
	}
	k, ok := keyNameMap()[string(buf[:len(name)])]
	return k, ok
}

func asciiPrefixFold(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		a, b := s[i], prefix[i]
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		if a != b {
			return false
		}
	}
	return true
}

func asciiEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

func stripModifierPrefix(s string) (tcell.ModMask, string, bool) {
	switch {
	case len(s) >= 6 && asciiPrefixFold(s, "shift") && (s[5] == '+' || s[5] == '-'):
		return tcell.ModShift, s[6:], true
	case len(s) >= 5 && asciiPrefixFold(s, "ctrl") && (s[4] == '+' || s[4] == '-'):
		return tcell.ModCtrl, s[5:], true
	case len(s) >= 4 && asciiPrefixFold(s, "alt") && (s[3] == '+' || s[3] == '-'):
		return tcell.ModAlt, s[4:], true
	case len(s) >= 5 && asciiPrefixFold(s, "meta") && (s[4] == '+' || s[4] == '-'):
		return tcell.ModMeta, s[5:], true
	case len(s) >= 6 && asciiPrefixFold(s, "super") && (s[5] == '+' || s[5] == '-'):
		return tcell.ModMeta, s[6:], true
	case len(s) >= 6 && asciiPrefixFold(s, "hyper") && (s[5] == '+' || s[5] == '-'):
		return tcell.ModHyper, s[6:], true
	default:
		return 0, s, false
	}
}

func ctrlKeyForRune(r rune) (tcell.Key, bool) {
	if r >= 'a' && r <= 'z' {
		return tcell.KeyCtrlA + tcell.Key(r-'a'), true
	}
	if r >= 'A' && r <= 'Z' {
		return tcell.KeyCtrlA + tcell.Key(r-'A'), true
	}
	switch r {
	case ' ', '@':
		return tcell.KeyCtrlSpace, true
	case '[':
		return tcell.KeyCtrlLeftSq, true
	case '\\':
		return tcell.KeyCtrlBackslash, true
	case ']':
		return tcell.KeyCtrlRightSq, true
	case '^':
		return tcell.KeyCtrlCarat, true
	case '_':
		return tcell.KeyCtrlUnderscore, true
	default:
		return 0, false
	}
}

func ParseKeySpec(pattern string) KeySpec {
	if pattern == "" {
		return KeySpec{}
	}
	var mod tcell.ModMask
	rest := pattern
	for {
		m, next, ok := stripModifierPrefix(rest)
		if !ok {
			break
		}
		mod |= m
		rest = next
	}
	if rest == "" {
		return KeySpec{}
	}
	if asciiEqualFold(rest, "space") {
		spec := KeySpec{
			raw:       pattern,
			runeVal:   ' ',
			runeLower: ' ',
			mod:       mod,
			isRune:    true,
			valid:     true,
		}
		if mod&tcell.ModCtrl != 0 {
			spec.ctrlKey = tcell.KeyCtrlSpace
			spec.hasCtrlAlias = true
		}
		return spec
	}
	if len(rest) >= 7 && asciiPrefixFold(rest, "rune[") && rest[len(rest)-1] == ']' {
		inner := rest[5 : len(rest)-1]
		r, sz := utf8.DecodeRuneInString(inner)
		if r == utf8.RuneError || sz != len(inner) {
			return KeySpec{}
		}
		spec := KeySpec{
			raw:       pattern,
			runeVal:   r,
			runeLower: unicode.ToLower(r),
			mod:       mod,
			isRune:    true,
			valid:     true,
		}
		if mod&tcell.ModCtrl != 0 {
			spec.ctrlKey, spec.hasCtrlAlias = ctrlKeyForRune(r)
		}
		return spec
	}
	if k, ok := lookupNamedKey(rest); ok {
		spec := KeySpec{
			raw:       pattern,
			key:       k,
			mod:       mod,
			isBacktab: k == tcell.KeyTab && mod == tcell.ModShift,
			valid:     true,
		}
		return spec
	}
	r, sz := utf8.DecodeRuneInString(rest)
	if r == utf8.RuneError || sz != len(rest) {
		return KeySpec{}
	}
	spec := KeySpec{
		raw:       pattern,
		runeVal:   r,
		runeLower: unicode.ToLower(r),
		mod:       mod,
		isRune:    true,
		valid:     true,
	}
	if mod&tcell.ModCtrl != 0 {
		spec.ctrlKey, spec.hasCtrlAlias = ctrlKeyForRune(r)
	}
	return spec
}

func (s KeySpec) Valid() bool { return s.valid }
func (s KeySpec) Raw() string { return s.raw }

func (s KeySpec) Canonical() string {
	if !s.valid {
		return ""
	}
	var b strings.Builder
	b.Grow(24)
	if s.mod&tcell.ModCtrl != 0 {
		b.WriteString("ctrl+")
	}
	if s.mod&tcell.ModAlt != 0 {
		b.WriteString("alt+")
	}
	if s.mod&tcell.ModShift != 0 {
		b.WriteString("shift+")
	}
	if s.mod&tcell.ModMeta != 0 {
		b.WriteString("meta+")
	}
	if s.mod&tcell.ModHyper != 0 {
		b.WriteString("hyper+")
	}
	if s.isRune {
		if s.runeVal == ' ' {
			b.WriteString("space")
		} else if s.mod == tcell.ModNone {
			b.WriteRune(s.runeVal)
		} else {
			b.WriteRune(s.runeLower)
		}
		return b.String()
	}
	if s.key >= tcell.KeyF1 && s.key <= tcell.KeyF64 {
		b.WriteByte('f')
		b.WriteString(strconv.Itoa(int(s.key-tcell.KeyF1) + 1))
		return b.String()
	}
	switch s.key {
	case tcell.KeyEnter:
		b.WriteString("enter")
	case tcell.KeyEsc:
		b.WriteString("esc")
	case tcell.KeyTab:
		b.WriteString("tab")
	case tcell.KeyBacktab:
		b.WriteString("backtab")
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		b.WriteString("backspace")
	case tcell.KeyDelete:
		b.WriteString("delete")
	case tcell.KeyInsert:
		b.WriteString("insert")
	case tcell.KeyUp:
		b.WriteString("up")
	case tcell.KeyDown:
		b.WriteString("down")
	case tcell.KeyLeft:
		b.WriteString("left")
	case tcell.KeyRight:
		b.WriteString("right")
	case tcell.KeyHome:
		b.WriteString("home")
	case tcell.KeyEnd:
		b.WriteString("end")
	case tcell.KeyPgUp:
		b.WriteString("pgup")
	case tcell.KeyPgDn:
		b.WriteString("pgdn")
	default:
		if name, ok := tcell.KeyNames[s.key]; ok {
			b.WriteString(strings.ToLower(name))
		}
	}
	return b.String()
}

func (s KeySpec) Matches(e *tcell.EventKey) bool {
	if !s.valid || e == nil {
		return false
	}
	ek := e.Key()
	em := e.Modifiers()
	if !s.isRune {
		if s.isBacktab && ek == tcell.KeyBacktab && em == tcell.ModNone {
			return true
		}
		if ek == s.key || (s.key == tcell.KeyBackspace && ek == tcell.KeyBackspace2) {
			return em == s.mod
		}
		return false
	}
	if s.hasCtrlAlias && ek == s.ctrlKey {
		return (em &^ tcell.ModCtrl) == (s.mod &^ tcell.ModCtrl)
	}
	if ek != tcell.KeyRune {
		return false
	}
	er := e.Rune()
	if s.mod == tcell.ModNone {
		if em != tcell.ModNone && em != tcell.ModShift {
			return false
		}
		return er == s.runeVal
	}
	if s.mod == tcell.ModAlt || s.mod == (tcell.ModAlt|tcell.ModShift) {
		if em != s.mod {
			return false
		}
		return er == s.runeVal || unicode.ToLower(er) == s.runeLower
	}
	if em != s.mod {
		return false
	}
	if s.mod&tcell.ModCtrl != 0 || s.mod&tcell.ModMeta != 0 || s.mod&tcell.ModHyper != 0 {
		return er == s.runeVal || unicode.ToLower(er) == s.runeLower
	}
	return er == s.runeVal
}

func ValidKeyPattern(pattern string) bool {
	return ParseKeySpec(pattern).Valid()
}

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
	return ParseKeySpec(pattern).Matches(e)
}
