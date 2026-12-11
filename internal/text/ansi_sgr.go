package text

import (
	"strconv"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

type sgrParams struct {
	input, sep string
	more       bool
}

func (p *sgrParams) next() string {
	part, tail, more := strings.Cut(p.input, p.sep)
	p.input, p.more = tail, more
	return part
}

func applySGR(style core.Style, input string) core.Style {
	p := sgrParams{input, ";", true}
	for p.more {
		part, sub, colon := strings.Cut(p.next(), ":")
		if part == "" && !colon {
			part = "0"
		}
		code := ansiByte(part)
		switch {
		case code == 38 || code == 48:
			color := ""
			if colon {
				color = sgrColonColor(sub)
			} else {
				color = p.color()
			}
			if color != "" && code == 38 {
				style = style.FG(color)
			} else if color != "" {
				style = style.BG(color)
			}
		case code == 4 && colon:
			style = sgrUnderline(style, ansiByte(sub))
		case !colon:
			style = sgrAttribute(style, code)
		}
	}
	return style
}

func sgrColonColor(input string) string {
	if strings.HasPrefix(input, "2:") && strings.Count(input, ":") == 4 {
		space, components, _ := strings.Cut(input[2:], ":")
		if space != "" && space != "0" {
			return ""
		}
		p := sgrParams{components, ":", true}
		return p.rgb()
	}
	p := sgrParams{input, ":", true}
	color := p.color()
	if p.more {
		return ""
	}
	return color
}

func (p *sgrParams) color() string {
	switch ansiByte(p.next()) {
	case 5:
		if n := ansiByte(p.next()); n >= 0 {
			return strconv.Itoa(n)
		}
	case 2:
		return p.rgb()
	default:
		p.more = false
	}
	return ""
}

func (p *sgrParams) rgb() string {
	const digits = "0123456789abcdef"
	var hex = [7]byte{'#'}
	valid := true
	for i := range 3 {
		n := ansiByte(p.next())
		if n < 0 {
			valid = false
			continue
		}
		hex[1+2*i], hex[2+2*i] = digits[n>>4], digits[n&15]
	}
	if !valid {
		return ""
	}
	return string(hex[:])
}

func ansiByte(s string) int {
	if s == "" {
		return -1
	}
	n := 0
	for i := 0; i < len(s); i++ {
		v := s[i] - '0'
		if v > 9 {
			return -1
		}
		n = n*10 + int(v)
		if n > 255 {
			return -1
		}
	}
	return n
}

func sgrAttribute(s core.Style, code int) core.Style {
	switch {
	case code >= 30 && code <= 37:
		return s.FG(strconv.Itoa(code - 30))
	case code >= 40 && code <= 47:
		return s.BG(strconv.Itoa(code - 40))
	case code >= 90 && code <= 97:
		return s.FG(strconv.Itoa(code - 90 + 8))
	case code >= 100 && code <= 107:
		return s.BG(strconv.Itoa(code - 100 + 8))
	}
	switch code {
	case 0:
		url, set := s.GetURL()
		s = s.Reset()
		if url != "" {
			return s.URL(url)
		}
		if set {
			return s.ResetURL()
		}
		return s
	case 1:
		return s.Bold(true)
	case 2:
		return s.Dim(true)
	case 3:
		return s.Italic(true)
	case 4:
		return s.UnderlineStyle(core.UnderlineSolid)
	case 7:
		return s.Reverse(true)
	case 9:
		return s.StrikeThrough(true)
	case 21:
		return s.UnderlineStyle(core.UnderlineDouble)
	case 22:
		return s.Bold(false).Dim(false)
	case 23:
		return s.Italic(false)
	case 24:
		return s.Underline(false)
	case 27:
		return s.Reverse(false)
	case 29:
		return s.StrikeThrough(false)
	case 39:
		return s.ResetFG()
	case 49:
		return s.ResetBG()
	}
	return s
}

func sgrUnderline(s core.Style, kind int) core.Style {
	styles := [...]core.UnderlineStyle{core.UnderlineNone, core.UnderlineSolid, core.UnderlineDouble, core.UnderlineCurly, core.UnderlineDotted, core.UnderlineDashed}
	if kind >= 0 && kind < len(styles) {
		return s.UnderlineStyle(styles[kind])
	}
	return s
}
