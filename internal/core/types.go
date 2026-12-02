package core

import (
	"fmt"

	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/gdamore/tcell/v2"
)

type Rect struct {
	X, Y, W, H int
}

func (r Rect) Width() int { return r.W }

func (r Rect) Height() int { return r.H }

func (r Rect) Intersect(other Rect) Rect {
	x, y := max(r.X, other.X), max(r.Y, other.Y)
	return Rect{
		X: x,
		Y: y,
		W: max(0, min(r.X+r.W, other.X+other.W)-x),
		H: max(0, min(r.Y+r.H, other.Y+other.H)-y),
	}
}

type Sides struct {
	Top, Right, Bottom, Left int
}

func (s Sides) Horizontal() int { return s.Left + s.Right }

func (s Sides) Vertical() int { return s.Top + s.Bottom }

func (s Sides) Add(other Sides) Sides {
	return Sides{
		Top:    s.Top + other.Top,
		Right:  s.Right + other.Right,
		Bottom: s.Bottom + other.Bottom,
		Left:   s.Left + other.Left,
	}
}

type BorderSides struct {
	Top, Right, Bottom, Left bool
}

func (b BorderSides) Any() bool { return b.Top || b.Right || b.Bottom || b.Left }

func (b BorderSides) All() bool { return b.Top && b.Right && b.Bottom && b.Left }

func (b BorderSides) Insets() Sides {
	var s Sides
	if b.Top {
		s.Top = 1
	}
	if b.Right {
		s.Right = 1
	}
	if b.Bottom {
		s.Bottom = 1
	}
	if b.Left {
		s.Left = 1
	}
	return s
}

type Canvas interface {
	Width() int
	Height() int
	Bounds() Rect
	SetCell(x, y int, r rune, st ...tcell.Style)
	Print(x, y int, text string, st ...tcell.Style)
	Printf(x, y int, st tcell.Style, format string, args ...any)
	Fill(r Rect, ch rune, st ...tcell.Style)
	LineH(x, y, w int, ch rune, st ...tcell.Style)
	LineV(x, y, h int, ch rune, st ...tcell.Style)
	IsFocused() bool
}

type Node struct {
	Type, ID            string
	Props               map[string]any
	Children            []*Node
	Rect, Clip          Rect
	LayoutText          string
	LayoutBound         bool
	LastPropText        string
	IntrinsicCache      [2]float64
	IntrinsicValid      bool
	MeasuredWidth       int
	MeasuredHeightCache float64
	MeasuredValid       bool
	ScrollExtent        int
	LinesCacheText      string
	LinesCacheWidth     int
	LinesCacheLimit     int
	LinesCacheWrap      bool
	LinesCacheValid     bool
	LinesCache          []text.WrappedLine
	InlineActions       map[string]any
	CustomPaint         func(c Canvas)
	RawKey              func(e *tcell.EventKey) bool
	PasteFn             func(text string) bool
}

type NodeError struct {
	Node     *Node
	Property string
	Err      error
}

func (e *NodeError) Error() string {
	context := "node <nil>"
	if e.Node != nil {
		context = fmt.Sprintf("node %q (type %q)", e.Node.ID, e.Node.Type)
	}
	if e.Property != "" {
		context += fmt.Sprintf(" property %q", e.Property)
	}
	return context + ": " + e.Err.Error()
}

func (e *NodeError) Unwrap() error { return e.Err }

type Operation struct {
	ID      string
	Props   map[string]any
	Tree    *Node
	Replace bool
}

type BorderGlyphs struct {
	Top         rune
	Bottom      rune
	Left        rune
	Right       rune
	TopLeft     rune
	TopRight    rune
	BottomLeft  rune
	BottomRight rune
}

var (
	SingleBorder  = BorderGlyphs{Top: '─', Bottom: '─', Left: '│', Right: '│', TopLeft: '┌', TopRight: '┐', BottomLeft: '└', BottomRight: '┘'}
	RoundedBorder = BorderGlyphs{Top: '─', Bottom: '─', Left: '│', Right: '│', TopLeft: '╭', TopRight: '╮', BottomLeft: '╰', BottomRight: '╯'}
	DoubleBorder  = BorderGlyphs{Top: '═', Bottom: '═', Left: '║', Right: '║', TopLeft: '╔', TopRight: '╗', BottomLeft: '╚', BottomRight: '╝'}
	ThickBorder   = BorderGlyphs{Top: '━', Bottom: '━', Left: '┃', Right: '┃', TopLeft: '┏', TopRight: '┓', BottomLeft: '┗', BottomRight: '┛'}
	ASCIIBorder   = BorderGlyphs{Top: '-', Bottom: '-', Left: '|', Right: '|', TopLeft: '+', TopRight: '+', BottomLeft: '+', BottomRight: '+'}
)

type Theme struct {
	Foreground      string
	Background      string
	FocusForeground string
}

type ThemePreset = Theme

func DefaultTheme() Theme {
	return Theme{Foreground: "#d8dee9", Background: "#171c26", FocusForeground: "#88c0d0"}
}

func TokyoNightTheme() Theme {
	return Theme{Foreground: "#c0caf5", Background: "#1a1b26", FocusForeground: "#7aa2f7"}
}

func CatppuccinTheme() Theme {
	return Theme{Foreground: "#cdd6f4", Background: "#1e1e2e", FocusForeground: "#89b4fa"}
}

func DraculaTheme() Theme {
	return Theme{Foreground: "#f8f8f2", Background: "#282a36", FocusForeground: "#bd93f9"}
}

func NordTheme() Theme {
	return Theme{Foreground: "#d8dee9", Background: "#2e3440", FocusForeground: "#88c0d0"}
}
