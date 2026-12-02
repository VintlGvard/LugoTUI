package terminal

import (
	"encoding/base64"
	"fmt"
	"io"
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

func ResolveThemeStyle(theme core.Theme, fgOverride, bgOverride string, bold, focused bool) tcell.Style {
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
