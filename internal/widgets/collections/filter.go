package collections

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func isEditingFilter(ctx *widgets.Context, n *widgets.Node) bool {
	s := ctx.State[n.ID]
	return s != nil && s.Collection != nil && s.Collection.Editing
}

func FilterActive(ctx *widgets.Context, n *widgets.Node) bool {
	if n == nil {
		return false
	}
	if n.Type == "list" && widgets.Flag(n, "always_filter") {
		return true
	}
	return (n.Type == "list" || n.Type == "tree") && widgets.Flag(n, "filterable") && isEditingFilter(ctx, n)
}

func CapturesFilterKey(ctx *widgets.Context, n *widgets.Node, e *tcell.EventKey) bool {
	if n.Type == "list" && widgets.Flag(n, "always_filter") {
		switch e.Key() {
		case tcell.KeyBackspace, tcell.KeyBackspace2, tcell.KeyCtrlU:
			return true
		case tcell.KeyRune:
			return e.Modifiers()&(tcell.ModCtrl|tcell.ModAlt|tcell.ModMeta) == 0 && unicode.IsPrint(e.Rune())
		case tcell.KeyEscape:
			return n.Cache.PopupOwner == "" && !widgets.IsPaletteList(n) && hasFilterQuery(ctx, n)
		}
		return false
	}
	if n.Type == "tree" && widgets.Flag(n, "filterable") && e.Key() == tcell.KeyEscape && hasFilterQuery(ctx, n) {
		return true
	}
	return FilterActive(ctx, n) && e.Key() != tcell.KeyCtrlV || n.Type == "filepicker" && isEditingFilter(ctx, n)
}

func hasFilterQuery(ctx *widgets.Context, n *widgets.Node) bool {
	if s := ctx.State[n.ID]; s != nil && s.Collection != nil {
		return s.Collection.Query != ""
	}
	return widgets.Str(n, "query", "") != ""
}

func PasteFilter(ctx *widgets.Context, n *widgets.Node, clean string) error {
	if clean == "" {
		return nil
	}
	s, c := State(ctx, n)
	next, err := appendFilterQuery(c.Query, clean)
	if err != nil {
		return err
	}
	if n.Type == "tree" {
		setTreeQuery(ctx, n, s, c, next)
		return nil
	}
	return changeListQuery(ctx, n, s, c, listItems(ctx, n, c), next)
}

func editFilterQuery(query string, e *tcell.EventKey) (string, error) {
	switch e.Key() {
	case tcell.KeyCtrlU, tcell.KeyEscape:
		return "", nil
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		g := text.Graphemes(query)
		if len(g) > 0 {
			return strings.Join(g[:len(g)-1], ""), nil
		}
	case tcell.KeyRune:
		return appendFilterQuery(query, string(e.Rune()))
	}
	return query, nil
}

func appendFilterQuery(query, suffix string) (string, error) {
	if len(query)+len(suffix) > core.MaxText {
		return "", fmt.Errorf("query exceeds 1 MiB")
	}
	return query + suffix, nil
}
