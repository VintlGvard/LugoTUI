package core

import (
	"fmt"
	"strings"
)

type UnderlineStyle string

const (
	UnderlineNone   UnderlineStyle = "none"
	UnderlineSolid  UnderlineStyle = "solid"
	UnderlineDouble UnderlineStyle = "double"
	UnderlineCurly  UnderlineStyle = "curly"
	UnderlineDotted UnderlineStyle = "dotted"
	UnderlineDashed UnderlineStyle = "dashed"
)

type CursorStyle string

const (
	CursorDefault           CursorStyle = "default"
	CursorBlock             CursorStyle = "block"
	CursorBar               CursorStyle = "bar"
	CursorUnderline         CursorStyle = "underline"
	CursorBlinkingBlock     CursorStyle = "blinking_block"
	CursorSteadyBlock       CursorStyle = "steady_block"
	CursorBlinkingBar       CursorStyle = "blinking_bar"
	CursorSteadyBar         CursorStyle = "steady_bar"
	CursorBlinkingUnderline CursorStyle = "blinking_underline"
	CursorSteadyUnderline   CursorStyle = "steady_underline"
)

func ValidCursorStyle(s string) bool {
	switch CursorStyle(strings.ToLower(s)) {
	case CursorDefault, CursorBlock, CursorBar, CursorUnderline,
		CursorBlinkingBlock, CursorSteadyBlock,
		CursorBlinkingBar, CursorSteadyBar,
		CursorBlinkingUnderline, CursorSteadyUnderline:
		return true
	default:
		return false
	}
}

func ValidUnderlineStyle(s string) bool {
	switch UnderlineStyle(strings.ToLower(s)) {
	case UnderlineNone, UnderlineSolid, UnderlineDouble, UnderlineCurly, UnderlineDotted, UnderlineDashed:
		return true
	default:
		return false
	}
}

func ValidateStyleURL(u string) error {
	if len(u) > 2048 {
		return fmt.Errorf("url exceeds 2048 bytes")
	}
	for i := 0; i < len(u); i++ {
		if u[i] < 0x20 || u[i] == 0x7f {
			return fmt.Errorf("url contains control character")
		}
	}
	return nil
}

const (
	styleSetFG uint16 = 1 << iota
	styleSetBG
	styleSetBold
	styleSetDim
	styleSetItalic
	styleSetUnderline
	styleSetUnderlineStyle
	styleSetUnderlineColor
	styleSetStrikeThrough
	styleSetReverse
	styleSetURL
)

const (
	styleValBold uint16 = 1 << iota
	styleValDim
	styleValItalic
	styleValUnderline
	styleValStrikeThrough
	styleValReverse
)

type Style struct {
	setMask        uint16
	valMask        uint16
	reset          bool
	fg             string
	bg             string
	underlineStyle UnderlineStyle
	underlineColor string
	url            string
}

func NewStyle() Style {
	return Style{}
}

func (s Style) IsZero() bool {
	return !s.reset && s.setMask == 0
}

func (s Style) IsReset() bool {
	return s.reset
}

func (s Style) Reset() Style {
	return Style{reset: true}
}

func (s Style) FG(color string) Style {
	if color == "" {
		s.setMask &^= styleSetFG
		s.fg = ""
		return s
	}
	s.setMask |= styleSetFG
	s.fg = color
	return s
}

func (s Style) ResetFG() Style {
	s.setMask |= styleSetFG
	s.fg = ""
	return s
}

func (s Style) BG(color string) Style {
	if color == "" {
		s.setMask &^= styleSetBG
		s.bg = ""
		return s
	}
	s.setMask |= styleSetBG
	s.bg = color
	return s
}

func (s Style) ResetBG() Style {
	s.setMask |= styleSetBG
	s.bg = ""
	return s
}

func (s Style) setBool(setBit, valBit uint16, v bool) Style {
	s.setMask |= setBit
	if v {
		s.valMask |= valBit
	} else {
		s.valMask &^= valBit
	}
	return s
}

func (s Style) Bold(v bool) Style {
	return s.setBool(styleSetBold, styleValBold, v)
}

func (s Style) Dim(v bool) Style {
	return s.setBool(styleSetDim, styleValDim, v)
}

func (s Style) Italic(v bool) Style {
	return s.setBool(styleSetItalic, styleValItalic, v)
}

func (s Style) Underline(v bool) Style {
	s = s.setBool(styleSetUnderline, styleValUnderline, v)
	if !v {
		s.setMask |= styleSetUnderlineStyle
		s.underlineStyle = UnderlineNone
	}
	return s
}

func (s Style) UnderlineStyle(us UnderlineStyle) Style {
	if us == "" {
		s.setMask &^= styleSetUnderlineStyle
		s.underlineStyle = ""
		return s
	}
	norm := UnderlineStyle(strings.ToLower(string(us)))
	s.setMask |= styleSetUnderlineStyle
	s.underlineStyle = norm
	s = s.setBool(styleSetUnderline, styleValUnderline, norm != UnderlineNone)
	return s
}

func (s Style) UnderlineColor(color string) Style {
	if color == "" {
		s.setMask &^= styleSetUnderlineColor
		s.underlineColor = ""
		return s
	}
	s.setMask |= styleSetUnderlineColor
	s.underlineColor = color
	return s
}

func (s Style) ResetUnderlineColor() Style {
	s.setMask |= styleSetUnderlineColor
	s.underlineColor = ""
	return s
}

func (s Style) StrikeThrough(v bool) Style {
	return s.setBool(styleSetStrikeThrough, styleValStrikeThrough, v)
}

func (s Style) Reverse(v bool) Style {
	return s.setBool(styleSetReverse, styleValReverse, v)
}

func (s Style) URL(u string) Style {
	if u == "" {
		s.setMask &^= styleSetURL
		s.url = ""
		return s
	}
	s.setMask |= styleSetURL
	s.url = u
	return s
}

func (s Style) ResetURL() Style {
	s.setMask |= styleSetURL
	s.url = ""
	return s
}

func (s Style) Foreground() (string, bool) {
	return s.fg, s.setMask&styleSetFG != 0
}

func (s Style) Background() (string, bool) {
	return s.bg, s.setMask&styleSetBG != 0
}

func (s Style) IsBold() (bool, bool) {
	return s.valMask&styleValBold != 0, s.setMask&styleSetBold != 0
}

func (s Style) IsDim() (bool, bool) {
	return s.valMask&styleValDim != 0, s.setMask&styleSetDim != 0
}

func (s Style) IsItalic() (bool, bool) {
	return s.valMask&styleValItalic != 0, s.setMask&styleSetItalic != 0
}

func (s Style) IsUnderline() (bool, bool) {
	return s.valMask&styleValUnderline != 0, s.setMask&styleSetUnderline != 0
}

func (s Style) GetUnderlineStyle() (UnderlineStyle, bool) {
	return s.underlineStyle, s.setMask&styleSetUnderlineStyle != 0
}

func (s Style) GetUnderlineColor() (string, bool) {
	return s.underlineColor, s.setMask&styleSetUnderlineColor != 0
}

func (s Style) IsStrikeThrough() (bool, bool) {
	return s.valMask&styleValStrikeThrough != 0, s.setMask&styleSetStrikeThrough != 0
}

func (s Style) IsReverse() (bool, bool) {
	return s.valMask&styleValReverse != 0, s.setMask&styleSetReverse != 0
}

func (s Style) GetURL() (string, bool) {
	return s.url, s.setMask&styleSetURL != 0
}

func (s Style) Merge(base Style) Style {
	if s.reset {
		return s
	}
	if s.setMask == 0 {
		return base
	}
	out := base
	if s.setMask&styleSetFG != 0 {
		out.setMask |= styleSetFG
		out.fg = s.fg
	}
	if s.setMask&styleSetBG != 0 {
		out.setMask |= styleSetBG
		out.bg = s.bg
	}
	if s.setMask&styleSetBold != 0 {
		out = out.Bold(s.valMask&styleValBold != 0)
	}
	if s.setMask&styleSetDim != 0 {
		out = out.Dim(s.valMask&styleValDim != 0)
	}
	if s.setMask&styleSetItalic != 0 {
		out = out.Italic(s.valMask&styleValItalic != 0)
	}
	if s.setMask&styleSetUnderline != 0 {
		out.setMask |= styleSetUnderline
		if s.valMask&styleValUnderline != 0 {
			out.valMask |= styleValUnderline
		} else {
			out.valMask &^= styleValUnderline
		}
	}
	if s.setMask&styleSetUnderlineStyle != 0 {
		out.setMask |= styleSetUnderlineStyle
		out.underlineStyle = s.underlineStyle
	}
	if s.setMask&styleSetUnderlineColor != 0 {
		out.setMask |= styleSetUnderlineColor
		out.underlineColor = s.underlineColor
	}
	if s.setMask&styleSetStrikeThrough != 0 {
		out = out.StrikeThrough(s.valMask&styleValStrikeThrough != 0)
	}
	if s.setMask&styleSetReverse != 0 {
		out = out.Reverse(s.valMask&styleValReverse != 0)
	}
	if s.setMask&styleSetURL != 0 {
		out.setMask |= styleSetURL
		out.url = s.url
	}
	return out
}

func (s Style) Validate() error {
	if us, ok := s.GetUnderlineStyle(); ok && us != "" && !ValidUnderlineStyle(string(us)) {
		return fmt.Errorf("invalid underline_style %q", us)
	}
	if u, ok := s.GetURL(); ok && u != "" {
		if err := ValidateStyleURL(u); err != nil {
			return err
		}
	}
	return nil
}

func StyleFromMap(m map[string]any) (Style, error) {
	var s Style
	if m == nil {
		return s, nil
	}
	if raw, exists := m["reset"]; exists {
		b, ok := raw.(bool)
		if !ok {
			return Style{}, fmt.Errorf("style.reset must be boolean")
		}
		if b {
			s = s.Reset()
		}
	}
	var hasUnderline bool
	var underlineVal bool
	var hasUnderlineStyle bool
	var underlineStyleVal UnderlineStyle
	for k, v := range m {
		switch k {
		case "reset":
		case "fg":
			str, ok := v.(string)
			if !ok {
				return Style{}, fmt.Errorf("style.fg must be string")
			}
			s = s.FG(str)
		case "bg":
			str, ok := v.(string)
			if !ok {
				return Style{}, fmt.Errorf("style.bg must be string")
			}
			s = s.BG(str)
		case "bold":
			b, ok := v.(bool)
			if !ok {
				return Style{}, fmt.Errorf("style.bold must be boolean")
			}
			s = s.Bold(b)
		case "dim":
			b, ok := v.(bool)
			if !ok {
				return Style{}, fmt.Errorf("style.dim must be boolean")
			}
			s = s.Dim(b)
		case "italic":
			b, ok := v.(bool)
			if !ok {
				return Style{}, fmt.Errorf("style.italic must be boolean")
			}
			s = s.Italic(b)
		case "underline":
			b, ok := v.(bool)
			if !ok {
				return Style{}, fmt.Errorf("style.underline must be boolean")
			}
			hasUnderline = true
			underlineVal = b
		case "underline_style":
			var us string
			switch x := v.(type) {
			case UnderlineStyle:
				us = string(x)
			case string:
				us = x
			default:
				return Style{}, fmt.Errorf("style.underline_style must be string")
			}
			if us != "" && !ValidUnderlineStyle(us) {
				return Style{}, fmt.Errorf("invalid underline_style %q", us)
			}
			if us != "" {
				hasUnderlineStyle = true
				underlineStyleVal = UnderlineStyle(us)
			}
		case "underline_color":
			str, ok := v.(string)
			if !ok {
				return Style{}, fmt.Errorf("style.underline_color must be string")
			}
			s = s.UnderlineColor(str)
		case "strikethrough":
			b, ok := v.(bool)
			if !ok {
				return Style{}, fmt.Errorf("style.strikethrough must be boolean")
			}
			s = s.StrikeThrough(b)
		case "reverse":
			b, ok := v.(bool)
			if !ok {
				return Style{}, fmt.Errorf("style.reverse must be boolean")
			}
			s = s.Reverse(b)
		case "url":
			str, ok := v.(string)
			if !ok {
				return Style{}, fmt.Errorf("style.url must be string")
			}
			if str != "" {
				if err := ValidateStyleURL(str); err != nil {
					return Style{}, err
				}
			}
			s = s.URL(str)
		default:
			return Style{}, fmt.Errorf("unknown style property %q", k)
		}
	}
	if hasUnderline {
		s = s.Underline(underlineVal)
	}
	if hasUnderlineStyle {
		s = s.UnderlineStyle(underlineStyleVal)
	}
	return s, nil
}

func StyleFromProps(props map[string]any) Style {
	if props == nil {
		return Style{}
	}
	var base Style
	switch raw := props["style"].(type) {
	case Style:
		base = raw
	case map[string]any:
		if parsed, err := StyleFromMap(raw); err == nil {
			base = parsed
		}
	}
	var direct Style
	if fg, ok := props["fg"].(string); ok && fg != "" {
		direct = direct.FG(fg)
	}
	if bg, ok := props["bg"].(string); ok && bg != "" {
		direct = direct.BG(bg)
	}
	if v, ok := props["bold"].(bool); ok {
		direct = direct.Bold(v)
	}
	if v, ok := props["dim"].(bool); ok {
		direct = direct.Dim(v)
	}
	if v, ok := props["italic"].(bool); ok {
		direct = direct.Italic(v)
	}
	if v, ok := props["underline"].(bool); ok {
		direct = direct.Underline(v)
	}
	switch raw := props["underline_style"].(type) {
	case UnderlineStyle:
		if raw != "" {
			direct = direct.UnderlineStyle(raw)
		}
	case string:
		if raw != "" {
			direct = direct.UnderlineStyle(UnderlineStyle(raw))
		}
	}
	if uc, ok := props["underline_color"].(string); ok && uc != "" {
		direct = direct.UnderlineColor(uc)
	}
	if v, ok := props["strikethrough"].(bool); ok {
		direct = direct.StrikeThrough(v)
	}
	if v, ok := props["reverse"].(bool); ok {
		direct = direct.Reverse(v)
	}
	if u, ok := props["url"].(string); ok && u != "" {
		direct = direct.URL(u)
	}
	return direct.Merge(base)
}
