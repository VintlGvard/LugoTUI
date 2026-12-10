package terminal

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/gdamore/tcell/v2"
)

type Canvas interface {
	Width() int
	Height() int
	Bounds() core.Rect
	SetCell(x, y int, r rune, st ...tcell.Style)
	Print(x, y int, text string, st ...tcell.Style)
	Printf(x, y int, st tcell.Style, format string, args ...any)
	Fill(r core.Rect, ch rune, st ...tcell.Style)
	LineH(x, y, w int, ch rune, st ...tcell.Style)
	LineV(x, y, h int, ch rune, st ...tcell.Style)
	IsFocused() bool
}

type CursorCanvas interface {
	SetCursor(x, y int)
	HideCursor()
	SetCursorStyle(style core.CursorStyle)
}

type ClusterCanvas interface {
	SetCluster(x, y int, cluster string, st ...tcell.Style)
}

type BlendCanvas interface {
	DimRect(r core.Rect, factor float64)
	BlendRect(r core.Rect, color tcell.Color, alpha float64)
}

type Clipboard interface {
	Read() (string, error)
	Write(text string) error
}

type OSC52Clipboard struct {
	mu   sync.RWMutex
	text string
	out  io.Writer
}

func NewOSC52Clipboard(out io.Writer) *OSC52Clipboard {
	return &OSC52Clipboard{out: out}
}

func (c *OSC52Clipboard) Read() (string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.text, nil
}

func (c *OSC52Clipboard) Write(text string) error {
	if len(text) > core.MaxText {
		return fmt.Errorf("clipboard text exceeds 1 MiB")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.out != nil {
		encoded := base64.StdEncoding.EncodeToString([]byte(text))
		if _, err := fmt.Fprintf(c.out, "\x1b]52;c;%s\x07", encoded); err != nil {
			return err
		}
	}
	c.text = text
	return nil
}

func ResolveCursorStyle(style core.CursorStyle, blink bool) tcell.CursorStyle {
	switch core.CursorStyle(strings.ToLower(string(style))) {
	case core.CursorBlock:
		if blink {
			return tcell.CursorStyleBlinkingBlock
		}
		return tcell.CursorStyleSteadyBlock
	case core.CursorBar:
		if blink {
			return tcell.CursorStyleBlinkingBar
		}
		return tcell.CursorStyleSteadyBar
	case core.CursorUnderline:
		if blink {
			return tcell.CursorStyleBlinkingUnderline
		}
		return tcell.CursorStyleSteadyUnderline
	case core.CursorBlinkingBlock:
		return tcell.CursorStyleBlinkingBlock
	case core.CursorSteadyBlock:
		return tcell.CursorStyleSteadyBlock
	case core.CursorBlinkingBar:
		return tcell.CursorStyleBlinkingBar
	case core.CursorSteadyBar:
		return tcell.CursorStyleSteadyBar
	case core.CursorBlinkingUnderline:
		return tcell.CursorStyleBlinkingUnderline
	case core.CursorSteadyUnderline:
		return tcell.CursorStyleSteadyUnderline
	default:
		return tcell.CursorStyleDefault
	}
}

func ResolveThemeTokens(theme core.Theme) core.Theme {
	return core.ResolveThemeTokens(theme)
}

func ResolveThemeStyle(theme core.Theme, fgOverride, bgOverride string, bold, focused bool) tcell.Style {
	theme = ResolveThemeTokens(theme)
	fg := theme.Foreground
	if focused {
		fg = theme.FocusForeground
	}
	if fgOverride != "" {
		fg = fgOverride
	}
	bg := theme.Background
	if bgOverride != "" {
		bg = bgOverride
	}
	return tcell.StyleDefault.Foreground(tcell.GetColor(fg)).Background(tcell.GetColor(bg)).Bold(bold)
}

func mapUnderlineStyle(us core.UnderlineStyle) tcell.UnderlineStyle {
	switch core.UnderlineStyle(strings.ToLower(string(us))) {
	case core.UnderlineSolid:
		return tcell.UnderlineStyleSolid
	case core.UnderlineDouble:
		return tcell.UnderlineStyleDouble
	case core.UnderlineCurly:
		return tcell.UnderlineStyleCurly
	case core.UnderlineDotted:
		return tcell.UnderlineStyleDotted
	case core.UnderlineDashed:
		return tcell.UnderlineStyleDashed
	default:
		return tcell.UnderlineStyleNone
	}
}

func ApplyStyle(base tcell.Style, style core.Style, cap CapabilityProfile) tcell.Style {
	st := base
	if style.IsReset() {
		st = tcell.StyleDefault
	}
	if style.IsZero() {
		return st
	}
	if fg, ok := style.Foreground(); ok {
		if fg == "" {
			st = st.Foreground(tcell.ColorDefault)
		} else {
			st = st.Foreground(ResolveColor(fg, cap))
		}
	}
	if bg, ok := style.Background(); ok {
		if bg == "" {
			st = st.Background(tcell.ColorDefault)
		} else {
			st = st.Background(ResolveColor(bg, cap))
		}
	}
	if v, ok := style.IsBold(); ok {
		st = st.Bold(v)
	}
	if v, ok := style.IsDim(); ok {
		st = st.Dim(v)
	}
	if v, ok := style.IsItalic(); ok {
		st = st.Italic(v)
	}
	if us, ok := style.GetUnderlineStyle(); ok {
		if cap.UnderlineStyle || us == core.UnderlineNone {
			st = st.Underline(mapUnderlineStyle(us))
		} else {
			st = st.Underline(true)
		}
	} else if v, ok := style.IsUnderline(); ok {
		st = st.Underline(v)
	}
	if uc, ok := style.GetUnderlineColor(); ok {
		if uc == "" || cap.NoColor || !cap.UnderlineStyle {
			st = st.Underline(tcell.ColorDefault)
		} else {
			st = st.Underline(ResolveColor(uc, cap))
		}
	}
	if v, ok := style.IsStrikeThrough(); ok {
		st = st.StrikeThrough(v)
	}
	if v, ok := style.IsReverse(); ok {
		st = st.Reverse(v)
	}
	if u, ok := style.GetURL(); ok {
		if cap.Hyperlinks {
			st = st.Url(u)
		} else {
			st = st.Url("")
		}
	}
	return st
}

func ResolveNodeStyle(theme core.Theme, style core.Style, focused bool, cap CapabilityProfile) tcell.Style {
	theme = ResolveThemeTokens(theme)
	fg := theme.Foreground
	if focused {
		fg = theme.FocusForeground
	}
	base := tcell.StyleDefault.Foreground(ResolveColor(fg, cap)).Background(ResolveColor(theme.Background, cap))
	return ApplyStyle(base, style, cap)
}

type CapabilityProfile struct {
	Name           string
	Colors         int
	TrueColor      bool
	NoColor        bool
	UTF8           bool
	Mouse          bool
	BracketedPaste bool
	OSC52          bool
	SyncOutput     bool
	CursorStyle    bool
	UnderlineStyle bool
	Hyperlinks     bool
	ExtendedKeys   bool
	Known          bool
}

func UnknownCapabilities() CapabilityProfile {
	return CapabilityProfile{
		Name: "unknown",
		UTF8: true,
	}
}

func DefaultCapabilities() CapabilityProfile {
	return CapabilityProfile{
		Name:           "default",
		Colors:         256,
		TrueColor:      true,
		UTF8:           true,
		Mouse:          true,
		BracketedPaste: true,
		OSC52:          true,
		CursorStyle:    true,
		UnderlineStyle: true,
		Hyperlinks:     true,
		ExtendedKeys:   true,
		Known:          true,
	}
}

func lookupEnvStr(lookup func(string) (string, bool), key string) string {
	if lookup == nil {
		return ""
	}
	v, _ := lookup(key)
	return v
}

func DetectCapabilities(s tcell.Screen) CapabilityProfile {
	return DetectCapabilitiesWithEnv(s, os.LookupEnv)
}

func DetectCapabilitiesWithEnv(s tcell.Screen, lookup func(string) (string, bool)) CapabilityProfile {
	if s == nil {
		return UnknownCapabilities()
	}
	noColor := lookupEnvStr(lookup, "NO_COLOR") != ""
	colors := s.Colors()
	charset := strings.ToUpper(s.CharacterSet())
	utf8 := charset == "" || strings.Contains(charset, "UTF")
	if _, isSim := s.(tcell.SimulationScreen); isSim {
		if noColor {
			colors = 0
		}
		return CapabilityProfile{
			Name:           "tcell",
			Colors:         colors,
			TrueColor:      !noColor,
			NoColor:        noColor,
			UTF8:           utf8,
			Mouse:          true,
			BracketedPaste: true,
			OSC52:          true,
			CursorStyle:    true,
			UnderlineStyle: true,
			Hyperlinks:     true,
			ExtendedKeys:   true,
			Known:          true,
		}
	}
	term := strings.ToLower(strings.TrimSpace(lookupEnvStr(lookup, "TERM")))
	if term == "dumb" {
		return CapabilityProfile{
			Name:    "dumb",
			Colors:  0,
			NoColor: noColor,
			UTF8:    utf8,
			Known:   true,
		}
	}
	colorterm := strings.ToLower(strings.TrimSpace(lookupEnvStr(lookup, "COLORTERM")))
	termProgram := strings.ToLower(strings.TrimSpace(lookupEnvStr(lookup, "TERM_PROGRAM")))
	trueColor := !noColor && (colors >= 1<<24 || strings.Contains(colorterm, "truecolor") || strings.Contains(colorterm, "24bit"))
	if noColor {
		colors = 0
	}
	modernTerm := strings.Contains(term, "kitty") ||
		strings.Contains(term, "wezterm") ||
		strings.Contains(term, "ghostty") ||
		strings.Contains(term, "alacritty") ||
		strings.Contains(term, "foot") ||
		strings.Contains(term, "contour") ||
		termProgram == "wezterm" ||
		termProgram == "ghostty" ||
		termProgram == "iterm.app" ||
		termProgram == "vscode" ||
		lookupEnvStr(lookup, "KITTY_WINDOW_ID") != "" ||
		lookupEnvStr(lookup, "WT_SESSION") != ""
	vte := lookupEnvStr(lookup, "VTE_VERSION") != ""
	_, hasTty := s.Tty()
	inTmux := lookupEnvStr(lookup, "TMUX") != ""
	return CapabilityProfile{
		Name:           "tcell",
		Colors:         colors,
		TrueColor:      trueColor,
		NoColor:        noColor,
		UTF8:           utf8,
		Mouse:          true,
		BracketedPaste: true,
		OSC52:          true,
		SyncOutput:     hasTty && !inTmux && modernTerm,
		CursorStyle:    true,
		UnderlineStyle: trueColor || modernTerm || vte,
		Hyperlinks:     trueColor || modernTerm || vte,
		ExtendedKeys:   modernTerm,
		Known:          true,
	}
}

const (
	SyncOutputBegin = "\x1b[?2026h"
	SyncOutputEnd   = "\x1b[?2026l"
	maxTitleBytes   = 256
)

func skipEscapeSequence(s string, i int) int {
	if i+1 >= len(s) {
		return i + 1
	}
	next := s[i+1]
	switch next {
	case '[':
		j := i + 2
		for j < len(s) {
			b := s[j]
			if b >= 0x40 && b <= 0x7e {
				return j + 1
			}
			if b < 0x20 || b > 0x3f {
				return j
			}
			j++
		}
		return len(s)
	case ']', 'P', 'X', '^', '_':
		j := i + 2
		for j < len(s) {
			if s[j] == 0x07 {
				return j + 1
			}
			if s[j] == 0x1b && j+1 < len(s) && s[j+1] == '\\' {
				return j + 2
			}
			j++
		}
		return len(s)
	default:
		if next >= 0x20 && next <= 0x7e {
			return i + 2
		}
		return i + 1
	}
}

func SanitizeTitle(title string) string {
	if title == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(min(len(title), maxTitleBytes))
	for i := 0; i < len(title); {
		if title[i] == 0x1b {
			i = skipEscapeSequence(title, i)
			continue
		}
		r, size := utf8.DecodeRuneInString(title[i:])
		i += size
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) || r == utf8.RuneError {
			continue
		}
		rw := utf8.RuneLen(r)
		if rw <= 0 || b.Len()+rw > maxTitleBytes {
			break
		}
		b.WriteRune(r)
	}
	return b.String()
}

type SessionLedger struct {
	AltScreen          bool
	MouseEnabled       bool
	MouseMotionEnabled bool
	PasteEnabled       bool
	FocusEnabled       bool
	SyncOutputEnabled  bool
	Title              string
	Restored           bool
	RestoreCalls       int
}

func (l *SessionLedger) Start(s tcell.Screen, mouse, paste, altScreen bool) {
	if l == nil || s == nil {
		return
	}
	l.AltScreen = altScreen
	l.SyncOutputEnabled = altScreen && DetectCapabilities(s).SyncOutput
	l.Restored = false
	l.SetMouseMode(s, mouse, false)
	if paste {
		s.EnablePaste()
		l.PasteEnabled = true
	}
}

func (l *SessionLedger) SetFocusReporting(s tcell.Screen, enabled bool) {
	if l == nil || s == nil {
		return
	}
	if enabled == l.FocusEnabled {
		return
	}
	if enabled {
		s.EnableFocus()
	} else {
		s.DisableFocus()
	}
	l.FocusEnabled = enabled
}

func (l *SessionLedger) SetTitle(s tcell.Screen, title string) {
	clean := SanitizeTitle(title)
	if l != nil {
		l.Title = clean
	}
	if s != nil {
		s.SetTitle(clean)
	}
}

func (l *SessionLedger) SetMouseMode(s tcell.Screen, enabled, motion bool) {
	if l == nil || s == nil {
		return
	}
	if !enabled {
		if l.MouseEnabled || l.MouseMotionEnabled {
			s.DisableMouse()
		}
		l.MouseEnabled = false
		l.MouseMotionEnabled = false
		return
	}
	if motion {
		if !l.MouseEnabled || !l.MouseMotionEnabled {
			s.EnableMouse(tcell.MouseMotionEvents)
		}
		l.MouseEnabled = true
		l.MouseMotionEnabled = true
		return
	}
	if !l.MouseEnabled || l.MouseMotionEnabled {
		s.EnableMouse(tcell.MouseDragEvents)
	}
	l.MouseEnabled = true
	l.MouseMotionEnabled = false
}

func (l *SessionLedger) Restore(s tcell.Screen) {
	if l == nil || l.Restored {
		return
	}
	l.Restored = true
	l.RestoreCalls++
	l.MouseEnabled = false
	l.MouseMotionEnabled = false
	hadFocus := l.FocusEnabled
	l.FocusEnabled = false
	if s == nil {
		return
	}
	if l.SyncOutputEnabled {
		if tty, ok := s.Tty(); ok && tty != nil {
			_, _ = io.WriteString(tty, SyncOutputEnd)
		}
	}
	s.SetCursorStyle(tcell.CursorStyleDefault)
	s.HideCursor()
	s.DisableMouse()
	s.DisablePaste()
	if hadFocus {
		s.DisableFocus()
	}
	s.Fini()
}

func (l *SessionLedger) Suspend(s tcell.Screen) error {
	if s == nil {
		return nil
	}
	if l != nil && l.SyncOutputEnabled {
		if tty, ok := s.Tty(); ok && tty != nil {
			_, _ = io.WriteString(tty, SyncOutputEnd)
		}
	}
	s.SetCursorStyle(tcell.CursorStyleDefault)
	s.HideCursor()
	s.DisableMouse()
	s.DisablePaste()
	if l != nil && l.FocusEnabled {
		s.DisableFocus()
	}
	return s.Suspend()
}

func (l *SessionLedger) Resume(s tcell.Screen) error {
	if s == nil {
		return nil
	}
	if err := s.Resume(); err != nil {
		return err
	}
	if l != nil {
		mouse := l.MouseEnabled
		motion := l.MouseMotionEnabled
		l.MouseEnabled = false
		l.MouseMotionEnabled = false
		l.SetMouseMode(s, mouse, motion)
		if l.PasteEnabled {
			s.EnablePaste()
		}
		if l.FocusEnabled {
			s.EnableFocus()
		}
		if l.Title != "" {
			s.SetTitle(l.Title)
		}
	}
	return nil
}
