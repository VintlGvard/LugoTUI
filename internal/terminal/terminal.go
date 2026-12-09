package terminal

import (
	"encoding/base64"
	"fmt"
	"io"
	"strings"
	"sync"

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

func ResolveThemeTokens(theme core.Theme) core.Theme {
	defaults := core.DefaultTheme()
	if theme.Foreground == "" {
		theme.Foreground = defaults.Foreground
	}
	if theme.Background == "" {
		theme.Background = defaults.Background
	}
	if theme.FocusForeground == "" {
		theme.FocusForeground = defaults.FocusForeground
	}
	if theme.AccentForeground == "" {
		theme.AccentForeground = theme.FocusForeground
	}
	if theme.MutedForeground == "" {
		theme.MutedForeground = theme.Foreground
	}
	if theme.BorderForeground == "" {
		theme.BorderForeground = theme.Foreground
	}
	if theme.ErrorForeground == "" {
		theme.ErrorForeground = theme.Foreground
	}
	return theme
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
			st = st.Foreground(tcell.GetColor(fg))
		}
	}
	if bg, ok := style.Background(); ok {
		if bg == "" {
			st = st.Background(tcell.ColorDefault)
		} else {
			st = st.Background(tcell.GetColor(bg))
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
		st = st.Underline(mapUnderlineStyle(us))
	} else if v, ok := style.IsUnderline(); ok {
		st = st.Underline(v)
	}
	if uc, ok := style.GetUnderlineColor(); ok {
		if uc == "" {
			st = st.Underline(tcell.ColorDefault)
		} else {
			st = st.Underline(tcell.GetColor(uc))
		}
	}
	if v, ok := style.IsStrikeThrough(); ok {
		st = st.StrikeThrough(v)
	}
	if v, ok := style.IsReverse(); ok {
		st = st.Reverse(v)
	}
	if u, ok := style.GetURL(); ok {
		st = st.Url(u)
	}
	_ = cap
	return st
}

func ResolveNodeStyle(theme core.Theme, style core.Style, focused bool, cap CapabilityProfile) tcell.Style {
	theme = ResolveThemeTokens(theme)
	fg := theme.Foreground
	if focused {
		fg = theme.FocusForeground
	}
	base := tcell.StyleDefault.Foreground(tcell.GetColor(fg)).Background(tcell.GetColor(theme.Background))
	return ApplyStyle(base, style, cap)
}

type CapabilityProfile struct {
	Name           string
	Colors         int
	TrueColor      bool
	UTF8           bool
	Mouse          bool
	BracketedPaste bool
	OSC52          bool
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
		UTF8:           true,
		Mouse:          true,
		BracketedPaste: true,
		OSC52:          true,
		Known:          true,
	}
}

func DetectCapabilities(s tcell.Screen) CapabilityProfile {
	if s == nil {
		return UnknownCapabilities()
	}
	colors := s.Colors()
	charset := strings.ToUpper(s.CharacterSet())
	utf8 := charset == "" || strings.Contains(charset, "UTF")
	return CapabilityProfile{
		Name:           "tcell",
		Colors:         colors,
		TrueColor:      colors >= 1<<24,
		UTF8:           utf8,
		Mouse:          true,
		BracketedPaste: true,
		OSC52:          true,
		Known:          true,
	}
}

type SessionLedger struct {
	AltScreen    bool
	MouseEnabled bool
	PasteEnabled bool
	Restored     bool
	RestoreCalls int
}

func (l *SessionLedger) Start(s tcell.Screen, mouse, paste, altScreen bool) {
	if l == nil || s == nil {
		return
	}
	l.AltScreen = altScreen
	l.Restored = false
	if mouse {
		s.EnableMouse(tcell.MouseDragEvents)
		l.MouseEnabled = true
	}
	if paste {
		s.EnablePaste()
		l.PasteEnabled = true
	}
}

func (l *SessionLedger) Restore(s tcell.Screen) {
	if l == nil || l.Restored {
		return
	}
	l.Restored = true
	l.RestoreCalls++
	if s == nil {
		return
	}
	s.HideCursor()
	s.DisableMouse()
	s.DisablePaste()
	s.Fini()
}
