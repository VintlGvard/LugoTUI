package lua

import (
	"fmt"
	"unicode"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/text"
	glua "github.com/yuin/gopher-lua"
)

func readBorderGlyphs(value glua.LValue, depth int, budget *Budget) (core.BorderGlyphs, error) {
	raw, err := LuaPlainBudget(value, depth, budget)
	if err != nil {
		return core.BorderGlyphs{}, err
	}
	fields, ok := raw.(map[string]any)
	if !ok {
		return core.BorderGlyphs{}, fmt.Errorf("border_glyphs must be a table of named glyphs")
	}
	var glyphs core.BorderGlyphs
	valid := map[string]*rune{
		"top": &glyphs.Top, "right": &glyphs.Right, "bottom": &glyphs.Bottom, "left": &glyphs.Left,
		"top_left": &glyphs.TopLeft, "top_right": &glyphs.TopRight,
		"bottom_left": &glyphs.BottomLeft, "bottom_right": &glyphs.BottomRight,
	}
	for name, value := range fields {
		target := valid[name]
		s, _ := value.(string)
		glyph, size := utf8.DecodeRuneInString(s)
		if target == nil || glyph == utf8.RuneError || size != len(s) || !unicode.IsPrint(glyph) || text.TextWidth(s) != 1 {
			return core.BorderGlyphs{}, fmt.Errorf("border_glyphs.%s must name a border position and contain one printable one-cell rune", name)
		}
		*target = glyph
	}
	return glyphs, nil
}
