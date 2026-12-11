package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	MaxNodes      = 4096
	MaxText       = 1 << 20
	MaxDepth      = 64
	MaxIDBytes    = 128
	MaxModelKeys  = 1024
	MaxValueDepth = 32
)

type Rect struct {
	X, Y, W, H int
}

func (r Rect) Width() int  { return r.W }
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
func (s Sides) Vertical() int   { return s.Top + s.Bottom }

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

func BorderTop() BorderSides    { return BorderSides{Top: true} }
func BorderRight() BorderSides  { return BorderSides{Right: true} }
func BorderBottom() BorderSides { return BorderSides{Bottom: true} }
func BorderLeft() BorderSides   { return BorderSides{Left: true} }
func BorderAll() BorderSides    { return BorderSides{Top: true, Right: true, Bottom: true, Left: true} }
func BorderNone() BorderSides   { return BorderSides{} }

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
	Foreground            string
	Background            string
	FocusForeground       string
	AccentForeground      string
	MutedForeground       string
	BorderForeground      string
	ErrorForeground       string
	SurfaceBackground     string
	PanelBackground       string
	ElevatedBackground    string
	SelectionForeground   string
	SelectionBackground   string
	SuccessForeground     string
	WarningForeground     string
	InfoForeground        string
	DisabledForeground    string
	FocusBorderForeground string
	ScrimColor            string
	ScrimAlpha            float64
	DiffAddForeground     string
	DiffAddBackground     string
	DiffRemoveForeground  string
	DiffRemoveBackground  string
	DiffContextForeground string
	SyntaxKeyword         string
	SyntaxString          string
	SyntaxComment         string
	SyntaxNumber          string
	SyntaxType            string
	SyntaxFunction        string
}

type ThemePreset = Theme

func DefaultTheme() Theme {
	return Theme{
		Foreground:            "#d8dee9",
		Background:            "#171c26",
		FocusForeground:       "#88c0d0",
		SurfaceBackground:     "#1d2432",
		PanelBackground:       "#222938",
		ElevatedBackground:    "#2a3244",
		SelectionForeground:   "#171c26",
		SelectionBackground:   "#88c0d0",
		SuccessForeground:     "#a3be8c",
		WarningForeground:     "#ebcb8b",
		InfoForeground:        "#81a1c1",
		DisabledForeground:    "#616e88",
		FocusBorderForeground: "#88c0d0",
		ScrimColor:            "#0b0e14",
		ScrimAlpha:            0.55,
		DiffAddForeground:     "#a3be8c",
		DiffAddBackground:     "#1e2f26",
		DiffRemoveForeground:  "#bf616a",
		DiffRemoveBackground:  "#342026",
		DiffContextForeground: "#8b95a7",
		SyntaxKeyword:         "#81a1c1",
		SyntaxString:          "#a3be8c",
		SyntaxComment:         "#616e88",
		SyntaxNumber:          "#b48ead",
		SyntaxType:            "#8fbcbb",
		SyntaxFunction:        "#88c0d0",
	}
}

func TokyoNightTheme() Theme {
	return Theme{
		Foreground:            "#c0caf5",
		Background:            "#1a1b26",
		FocusForeground:       "#7aa2f7",
		SurfaceBackground:     "#1f2335",
		PanelBackground:       "#24283b",
		ElevatedBackground:    "#292e42",
		SelectionForeground:   "#1a1b26",
		SelectionBackground:   "#7aa2f7",
		SuccessForeground:     "#9ece6a",
		WarningForeground:     "#e0af68",
		InfoForeground:        "#7dcfff",
		DisabledForeground:    "#565f89",
		FocusBorderForeground: "#7aa2f7",
		ScrimColor:            "#0f1018",
		ScrimAlpha:            0.55,
		DiffAddForeground:     "#9ece6a",
		DiffAddBackground:     "#20303b",
		DiffRemoveForeground:  "#f7768e",
		DiffRemoveBackground:  "#37222c",
		DiffContextForeground: "#737aa2",
		SyntaxKeyword:         "#bb9af7",
		SyntaxString:          "#9ece6a",
		SyntaxComment:         "#565f89",
		SyntaxNumber:          "#ff9e64",
		SyntaxType:            "#2ac3de",
		SyntaxFunction:        "#7aa2f7",
	}
}

func CatppuccinTheme() Theme {
	return Theme{
		Foreground:            "#cdd6f4",
		Background:            "#1e1e2e",
		FocusForeground:       "#89b4fa",
		SurfaceBackground:     "#242436",
		PanelBackground:       "#313244",
		ElevatedBackground:    "#45475a",
		SelectionForeground:   "#1e1e2e",
		SelectionBackground:   "#89b4fa",
		SuccessForeground:     "#a6e3a1",
		WarningForeground:     "#f9e2af",
		InfoForeground:        "#89dceb",
		DisabledForeground:    "#6c7086",
		FocusBorderForeground: "#89b4fa",
		ScrimColor:            "#11111b",
		ScrimAlpha:            0.55,
		DiffAddForeground:     "#a6e3a1",
		DiffAddBackground:     "#25342e",
		DiffRemoveForeground:  "#f38ba8",
		DiffRemoveBackground:  "#3b242f",
		DiffContextForeground: "#9399b2",
		SyntaxKeyword:         "#cba6f7",
		SyntaxString:          "#a6e3a1",
		SyntaxComment:         "#6c7086",
		SyntaxNumber:          "#fab387",
		SyntaxType:            "#94e2d5",
		SyntaxFunction:        "#89b4fa",
	}
}

func DraculaTheme() Theme {
	return Theme{
		Foreground:            "#f8f8f2",
		Background:            "#282a36",
		FocusForeground:       "#bd93f9",
		SurfaceBackground:     "#2e303e",
		PanelBackground:       "#343746",
		ElevatedBackground:    "#44475a",
		SelectionForeground:   "#282a36",
		SelectionBackground:   "#bd93f9",
		SuccessForeground:     "#50fa7b",
		WarningForeground:     "#f1fa8c",
		InfoForeground:        "#8be9fd",
		DisabledForeground:    "#6272a4",
		FocusBorderForeground: "#bd93f9",
		ScrimColor:            "#15161e",
		ScrimAlpha:            0.55,
		DiffAddForeground:     "#50fa7b",
		DiffAddBackground:     "#233a30",
		DiffRemoveForeground:  "#ff5555",
		DiffRemoveBackground:  "#40242c",
		DiffContextForeground: "#6272a4",
		SyntaxKeyword:         "#ff79c6",
		SyntaxString:          "#f1fa8c",
		SyntaxComment:         "#6272a4",
		SyntaxNumber:          "#bd93f9",
		SyntaxType:            "#8be9fd",
		SyntaxFunction:        "#50fa7b",
	}
}

func NordTheme() Theme {
	return Theme{
		Foreground:            "#d8dee9",
		Background:            "#2e3440",
		FocusForeground:       "#88c0d0",
		SurfaceBackground:     "#333a47",
		PanelBackground:       "#3b4252",
		ElevatedBackground:    "#434c5e",
		SelectionForeground:   "#2e3440",
		SelectionBackground:   "#88c0d0",
		SuccessForeground:     "#a3be8c",
		WarningForeground:     "#ebcb8b",
		InfoForeground:        "#81a1c1",
		DisabledForeground:    "#616e88",
		FocusBorderForeground: "#88c0d0",
		ScrimColor:            "#191d24",
		ScrimAlpha:            0.55,
		DiffAddForeground:     "#a3be8c",
		DiffAddBackground:     "#2a3934",
		DiffRemoveForeground:  "#bf616a",
		DiffRemoveBackground:  "#3f2c33",
		DiffContextForeground: "#7b88a1",
		SyntaxKeyword:         "#81a1c1",
		SyntaxString:          "#a3be8c",
		SyntaxComment:         "#616e88",
		SyntaxNumber:          "#b48ead",
		SyntaxType:            "#8fbcbb",
		SyntaxFunction:        "#88c0d0",
	}
}

func ResolveThemeTokens(theme Theme) Theme {
	defaults := DefaultTheme()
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
	if theme.SurfaceBackground == "" {
		theme.SurfaceBackground = theme.Background
	}
	if theme.PanelBackground == "" {
		theme.PanelBackground = theme.SurfaceBackground
	}
	if theme.ElevatedBackground == "" {
		theme.ElevatedBackground = theme.PanelBackground
	}
	if theme.SelectionForeground == "" {
		theme.SelectionForeground = theme.Background
	}
	if theme.SelectionBackground == "" {
		theme.SelectionBackground = theme.FocusForeground
	}
	if theme.SuccessForeground == "" {
		theme.SuccessForeground = defaults.SuccessForeground
	}
	if theme.WarningForeground == "" {
		theme.WarningForeground = defaults.WarningForeground
	}
	if theme.InfoForeground == "" {
		theme.InfoForeground = theme.AccentForeground
	}
	if theme.DisabledForeground == "" {
		theme.DisabledForeground = theme.MutedForeground
	}
	if theme.FocusBorderForeground == "" {
		theme.FocusBorderForeground = theme.FocusForeground
	}
	if theme.ScrimColor == "" {
		theme.ScrimColor = defaults.ScrimColor
	}
	if !Finite(theme.ScrimAlpha) || theme.ScrimAlpha <= 0 {
		theme.ScrimAlpha = defaults.ScrimAlpha
	} else if theme.ScrimAlpha > 1 {
		theme.ScrimAlpha = 1
	}
	if theme.DiffAddForeground == "" {
		theme.DiffAddForeground = theme.SuccessForeground
	}
	if theme.DiffAddBackground == "" {
		theme.DiffAddBackground = defaults.DiffAddBackground
	}
	if theme.DiffRemoveForeground == "" {
		theme.DiffRemoveForeground = theme.ErrorForeground
	}
	if theme.DiffRemoveBackground == "" {
		theme.DiffRemoveBackground = defaults.DiffRemoveBackground
	}
	if theme.DiffContextForeground == "" {
		theme.DiffContextForeground = theme.MutedForeground
	}
	if theme.SyntaxKeyword == "" {
		theme.SyntaxKeyword = theme.AccentForeground
	}
	if theme.SyntaxString == "" {
		theme.SyntaxString = theme.SuccessForeground
	}
	if theme.SyntaxComment == "" {
		theme.SyntaxComment = theme.MutedForeground
	}
	if theme.SyntaxNumber == "" {
		theme.SyntaxNumber = theme.WarningForeground
	}
	if theme.SyntaxType == "" {
		theme.SyntaxType = theme.InfoForeground
	}
	if theme.SyntaxFunction == "" {
		theme.SyntaxFunction = theme.FocusForeground
	}
	return theme
}

type HostEvent struct {
	Action  string `json:"action"`
	Payload any    `json:"payload"`
}

const (
	OriginProgram = "program"
	OriginKeymap  = "keymap"
	OriginHelp    = "help"
	OriginWidget  = "widget"
	OriginFocus   = "focus"
	OriginIPC     = "ipc"
	OriginTask    = "task"
	OriginHost    = "host"
)

type Command struct {
	ID      string
	Origin  string
	NodeID  string
	Focus   string
	Payload map[string]any
}

type CommandGuard func(cmd Command) error

type NodeError struct {
	NodeID   string
	NodeType string
	Node     *Node
	NodeRef  any
	Property string
	Err      error
	Path     string
	Source   SourceLocation
}

func (e *NodeError) Error() string {
	nodeID, nodeType := e.NodeID, e.NodeType
	if e.Node != nil {
		nodeID, nodeType = e.Node.ID, e.Node.Type
	}
	ctx := "node <nil>"
	if nodeType != "" && !IsKnownComponentType(nodeType) {
		nodeType = "unknown"
	}
	if nodeID != "" || nodeType != "" || e.Node != nil {
		ctx = fmt.Sprintf("node %q (type %q)", DiagnosticLabel(nodeID), nodeType)
	}
	reason, unknown := nodeReason(nodeType, e.Err)
	if e.Property != "" && !unknown {
		ctx += fmt.Sprintf(" property %q", DiagnosticLabel(e.Property))
	}
	if e.Path != "" {
		ctx += " at " + e.Path
	}
	if e.Source.Line > 0 {
		ctx = e.Source.String() + ": " + ctx
	}
	return ctx + ": " + reason
}

func (e *NodeError) Unwrap() error { return e.Err }

func Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func FloatVal(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	default:
		return 0, false
	}
}

func StrMap(props map[string]any, key, fallback string) string {
	if props == nil {
		return fallback
	}
	if v, ok := props[key].(string); ok {
		return v
	}
	return fallback
}

func NumMap(props map[string]any, key string, fallback float64) float64 {
	if props == nil {
		return fallback
	}
	if v, ok := FloatVal(props[key]); ok {
		return v
	}
	return fallback
}

func FlagMap(props map[string]any, key string) bool {
	if props == nil {
		return false
	}
	v, _ := props[key].(bool)
	return v
}

func Str(n *Node, key, fallback string) string {
	if n == nil {
		return fallback
	}
	return StrMap(n.Props, key, fallback)
}

func Num(n *Node, key string, fallback float64) float64 {
	if n == nil {
		return fallback
	}
	return NumMap(n.Props, key, fallback)
}

func Flag(n *Node, key string) bool {
	if n == nil {
		return false
	}
	return FlagMap(n.Props, key)
}

func IsFocusableKind(nodeType string, props map[string]any, hasRawKey, hasPaste bool) bool {
	return !FlagMap(props, "disabled") && !FlagMap(props, "hidden") && (componentSchemaMap[nodeType].Focusable || FlagMap(props, "focusable") || hasRawKey || hasPaste)
}

func Focusable(n *Node) bool {
	if n == nil {
		return false
	}
	return IsFocusableKind(n.Type, n.Props, false, n.PasteFn != nil)
}

func estimateStringBytes(s string) int {
	total := 2 + len(s)
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b == '"' || b == '\\' {
			total++
		} else if b < 0x20 {
			switch b {
			case '\b', '\f', '\n', '\r', '\t':
				total++
			default:
				total += 5
			}
		}
	}
	return total
}

func estimateIntBytes(v int64) int {
	if v == 0 {
		return 1
	}
	n := 0
	u := uint64(v)
	if v < 0 {
		n = 1
		u = uint64(-v)
	}
	for u > 0 {
		n++
		u /= 10
	}
	return n
}

var errModelTooLarge = errors.New("model exceeds 1 MiB")

func estimateBytes(v any, depth, limit int) (int, error) {
	if depth > MaxDepth {
		return 0, errors.New("value nesting exceeds 64")
	}
	var size int
	switch x := v.(type) {
	case nil:
		size = 4
	case bool:
		if x {
			size = 4
		} else {
			size = 5
		}
	case int:
		size = estimateIntBytes(int64(x))
	case int64:
		size = estimateIntBytes(x)
	case float64:
		if !Finite(x) {
			return 0, errors.New("unsupported non-finite float")
		}
		var buf [32]byte
		size = len(strconv.AppendFloat(buf[:0], x, 'g', -1, 64))
	case float32:
		f := float64(x)
		if !Finite(f) {
			return 0, errors.New("unsupported non-finite float")
		}
		var buf [32]byte
		size = len(strconv.AppendFloat(buf[:0], f, 'g', -1, 32))
	case string:
		size = estimateStringBytes(x)
	case UnderlineStyle:
		size = estimateStringBytes(string(x))
	case Style:
		size = 32 + len(x.fg) + len(x.bg) + len(x.underlineStyle) + len(x.underlineColor) + len(x.url)
	case []string:
		if x == nil {
			size = 4
			break
		}
		total := 2
		for i, s := range x {
			if i > 0 {
				total++
			}
			total += estimateStringBytes(s)
			if limit > 0 && total > limit {
				return 0, errModelTooLarge
			}
		}
		size = total
	case []any:
		if x == nil {
			size = 4
			break
		}
		total := 2
		for i, item := range x {
			if i > 0 {
				total++
			}
			subLimit := 0
			if limit > 0 {
				subLimit = limit - total
				if subLimit <= 0 {
					return 0, errModelTooLarge
				}
			}
			n, err := estimateBytes(item, depth+1, subLimit)
			if err != nil {
				return 0, err
			}
			total += n
			if limit > 0 && total > limit {
				return 0, errModelTooLarge
			}
		}
		size = total
	case map[string]any:
		if x == nil {
			size = 4
			break
		}
		total := 2
		first := true
		for k, item := range x {
			if !first {
				total++
			}
			first = false
			total += estimateStringBytes(k) + 1
			subLimit := 0
			if limit > 0 {
				subLimit = limit - total
				if subLimit <= 0 {
					return 0, errModelTooLarge
				}
			}
			vn, err := estimateBytes(item, depth+1, subLimit)
			if err != nil {
				return 0, err
			}
			total += vn
			if limit > 0 && total > limit {
				return 0, errModelTooLarge
			}
		}
		size = total
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return 0, err
		}
		size = len(b)
	}
	if limit > 0 && size > limit {
		return 0, errModelTooLarge
	}
	return size, nil
}

func EstimateBytes(v any) (int, error) {
	return estimateBytes(v, 0, 0)
}

func ValidateModel(data map[string]any) error {
	if len(data) > MaxModelKeys {
		return errors.New("model exceeds 1024 keys")
	}
	_, err := estimateBytes(data, 0, MaxText)
	return err
}

func cloneValue(v any, depth int) (any, error) {
	if depth > MaxValueDepth {
		return nil, errors.New("value nesting exceeds 32")
	}
	switch value := v.(type) {
	case map[string]any:
		cp := make(map[string]any, len(value))
		for key, item := range value {
			cloned, err := cloneValue(item, depth+1)
			if err != nil {
				return nil, err
			}
			cp[key] = cloned
		}
		return cp, nil
	case []any:
		cp := make([]any, len(value))
		for i, item := range value {
			cloned, err := cloneValue(item, depth+1)
			if err != nil {
				return nil, err
			}
			cp[i] = cloned
		}
		return cp, nil
	case []int:
		return append([]int(nil), value...), nil
	case []float64:
		return append([]float64(nil), value...), nil
	case []string:
		return append([]string(nil), value...), nil
	case []EditorSpan:
		return append([]EditorSpan(nil), value...), nil
	case ChoiceOption:
		return cloneValue(value.fields(), depth)
	case []ChoiceOption:
		options := make([]any, len(value))
		for i, option := range value {
			options[i] = option.fields()
		}
		return options, nil
	case ListItem:
		return cloneValue(value.fields(), depth)
	case []ListItem:
		items := make([]any, len(value))
		for i, item := range value {
			cloned, err := cloneValue(item.fields(), depth+1)
			if err != nil {
				return nil, err
			}
			items[i] = cloned
		}
		return items, nil
	case TableRow:
		return cloneValue(map[string]any{"id": value.ID, "cells": value.Cells}, depth)
	case []TableRow:
		rows := make([]any, len(value))
		for i, row := range value {
			cloned, err := cloneValue(row, depth+1)
			if err != nil {
				return nil, err
			}
			rows[i] = cloned
		}
		return rows, nil
	case TreeItemSpec:
		return cloneValue(value.fields(), depth)
	case []TreeItemSpec:
		items := make([]any, len(value))
		for i, item := range value {
			cloned, err := cloneValue(item, depth+1)
			if err != nil {
				return nil, err
			}
			items[i] = cloned
		}
		return items, nil
	case BorderGlyphs, Sides, BorderSides, Rect, Theme, Style, UnderlineStyle, CursorStyle, Layer, StyledDocument:
		return v, nil
	case nil, string, bool, int, int64, float32, float64:
		return v, nil
	default:
		return nil, fmt.Errorf("unsupported Go type %T", v)
	}
}

func CloneValue(v any) (any, error) {
	return cloneValue(v, 0)
}

func CopyValue(v any) any {
	cloned, err := cloneValue(v, 0)
	if err != nil {
		return nil
	}
	return cloned
}

func ExtractPayloadText(payload any) string {
	switch v := payload.(type) {
	case string:
		return v
	case map[string]any:
		if s, ok := v["value"].(string); ok {
			return s
		}
		if s, ok := v["text"].(string); ok {
			return s
		}
		if s, ok := v["path"].(string); ok {
			return s
		}
	}
	return fmt.Sprint(payload)
}

func ExtractPayloadIndexAndValue(payload any) (int, any) {
	if m, ok := payload.(map[string]any); ok {
		idx := 0
		if f, ok := FloatVal(m["index"]); ok {
			idx = int(f)
		}
		if v, exists := m["value"]; exists {
			return idx, v
		}
		if v, exists := m["path"]; exists {
			return idx, v
		}
		return idx, m
	}
	return 0, payload
}

func nonNegInt(v any) (int, bool) {
	f, ok := FloatVal(v)
	if !ok || !Finite(f) {
		return 0, false
	}
	return max(0, int(f)), true
}

func PropSidesMap(props map[string]any, base string) Sides {
	if props == nil || base == "" {
		return Sides{}
	}
	var sides Sides
	switch raw := props[base].(type) {
	case Sides:
		sides = Sides{
			Top:    max(0, raw.Top),
			Right:  max(0, raw.Right),
			Bottom: max(0, raw.Bottom),
			Left:   max(0, raw.Left),
		}
	case map[string]any:
		if v, ok := nonNegInt(raw["x"]); ok {
			sides.Left, sides.Right = v, v
		}
		if v, ok := nonNegInt(raw["horizontal"]); ok {
			sides.Left, sides.Right = v, v
		}
		if v, ok := nonNegInt(raw["y"]); ok {
			sides.Top, sides.Bottom = v, v
		}
		if v, ok := nonNegInt(raw["vertical"]); ok {
			sides.Top, sides.Bottom = v, v
		}
		if v, ok := nonNegInt(raw["top"]); ok {
			sides.Top = v
		}
		if v, ok := nonNegInt(raw["right"]); ok {
			sides.Right = v
		}
		if v, ok := nonNegInt(raw["bottom"]); ok {
			sides.Bottom = v
		}
		if v, ok := nonNegInt(raw["left"]); ok {
			sides.Left = v
		}
	case []int:
		sides = sidesFromSlice(raw)
	case []float64:
		sides = sidesFromSlice(raw)
	case []any:
		sides = sidesFromSlice(raw)
	default:
		if v, ok := nonNegInt(raw); ok {
			sides = Sides{Top: v, Right: v, Bottom: v, Left: v}
		}
	}
	for _, k := range [2]string{base + "_x", base + "_horizontal"} {
		if v, ok := nonNegInt(props[k]); ok {
			sides.Left, sides.Right = v, v
		}
	}
	for _, k := range [2]string{base + "_y", base + "_vertical"} {
		if v, ok := nonNegInt(props[k]); ok {
			sides.Top, sides.Bottom = v, v
		}
	}
	if v, ok := nonNegInt(props[base+"_top"]); ok {
		sides.Top = v
	}
	if v, ok := nonNegInt(props[base+"_right"]); ok {
		sides.Right = v
	}
	if v, ok := nonNegInt(props[base+"_bottom"]); ok {
		sides.Bottom = v
	}
	if v, ok := nonNegInt(props[base+"_left"]); ok {
		sides.Left = v
	}
	return sides
}

func PropSides(n *Node, base string) Sides {
	if n == nil {
		return Sides{}
	}
	return PropSidesMap(n.Props, base)
}

func sidesFromSlice[T any](vals []T) Sides {
	get := func(i int) int {
		if i >= len(vals) {
			return 0
		}
		v, _ := nonNegInt(vals[i])
		return v
	}
	switch len(vals) {
	case 0:
		return Sides{}
	case 1:
		v := get(0)
		return Sides{Top: v, Right: v, Bottom: v, Left: v}
	case 2:
		v, h := get(0), get(1)
		return Sides{Top: v, Right: h, Bottom: v, Left: h}
	case 3:
		h := get(1)
		return Sides{Top: get(0), Right: h, Bottom: get(2), Left: h}
	default:
		return Sides{Top: get(0), Right: get(1), Bottom: get(2), Left: get(3)}
	}
}

func borderSidesFromMap(m map[string]any) BorderSides {
	var bs BorderSides
	if v, ok := m["top"].(bool); ok {
		bs.Top = v
	}
	if v, ok := m["right"].(bool); ok {
		bs.Right = v
	}
	if v, ok := m["bottom"].(bool); ok {
		bs.Bottom = v
	}
	if v, ok := m["left"].(bool); ok {
		bs.Left = v
	}
	return bs
}

func BorderSidesFromProps(nodeType string, props map[string]any) BorderSides {
	if props == nil && nodeType != "panel" {
		return BorderSides{}
	}
	var sides BorderSides
	switch b := props["border"].(type) {
	case BorderSides:
		sides = b
	case map[string]any:
		sides = borderSidesFromMap(b)
	default:
		all := nodeType == "panel"
		if flagBool, ok := b.(bool); ok {
			all = flagBool
		} else if s, ok := b.(string); ok {
			lower := strings.ToLower(s)
			if lower == "none" || lower == "false" {
				all = false
			} else if s != "" {
				all = true
			}
		}
		if _, ok := props["border_glyphs"].(BorderGlyphs); ok {
			all = true
		}
		if strings.EqualFold(StrMap(props, "border_style", ""), "none") {
			all = false
		}
		sides = BorderSides{Top: all, Right: all, Bottom: all, Left: all}
	}
	switch bs := props["border_sides"].(type) {
	case BorderSides:
		sides = bs
	case map[string]any:
		sides = borderSidesFromMap(bs)
	}
	if v, ok := props["border_top"].(bool); ok {
		sides.Top = v
	}
	if v, ok := props["border_right"].(bool); ok {
		sides.Right = v
	}
	if v, ok := props["border_bottom"].(bool); ok {
		sides.Bottom = v
	}
	if v, ok := props["border_left"].(bool); ok {
		sides.Left = v
	}
	return sides
}

func NodeBorderSides(n *Node) BorderSides {
	if n == nil {
		return BorderSides{}
	}
	return BorderSidesFromProps(n.Type, n.Props)
}

func ContentRect(rect Rect, nodeType string, props map[string]any) Rect {
	insets := PropSidesMap(props, "padding").Add(BorderSidesFromProps(nodeType, props).Insets())
	return Rect{
		X: rect.X + insets.Left,
		Y: rect.Y + insets.Top,
		W: max(0, rect.W-insets.Horizontal()),
		H: max(0, rect.H-insets.Vertical()),
	}
}
