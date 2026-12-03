package render

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func ThemeStyle(theme core.Theme, n *widgets.Node, focused bool) tcell.Style {
	return terminal.ResolveThemeStyle(theme, widgets.Str(n, "fg", ""), widgets.Str(n, "bg", ""), widgets.Flag(n, "bold"), focused)
}

func BorderGlyphsFor(n *widgets.Node) (bool, core.BorderGlyphs) {
	if !widgets.NodeBorderSides(n).Any() {
		return false, core.BorderGlyphs{}
	}
	if bg, ok := n.Props["border_glyphs"].(core.BorderGlyphs); ok {
		return true, bg
	}
	bVal := n.Props["border"]
	styleName := widgets.Str(n, "border_style", "")
	if s, ok := bVal.(string); ok && s != "" && s != "false" {
		styleName = s
	}
	switch strings.ToLower(styleName) {
	case "rounded":
		return true, core.RoundedBorder
	case "double":
		return true, core.DoubleBorder
	case "thick", "heavy":
		return true, core.ThickBorder
	case "ascii":
		return true, core.ASCIIBorder
	default:
		return true, core.SingleBorder
	}
}
