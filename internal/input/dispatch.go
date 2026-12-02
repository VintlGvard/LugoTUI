package input

import (
	"sort"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/gdamore/tcell/v2"
)

type Options struct {
	Focus      *State
	Keymap     map[string]string
	SpatialNav bool
	CloseModal func(id string) error
}

func keyEventPayload(id, focus string, e *tcell.EventKey) map[string]any {
	return map[string]any{
		"id":    id,
		"key":   e.Name(),
		"focus": focus,
		"rune":  string(e.Rune()),
		"ctrl":  e.Modifiers()&tcell.ModCtrl != 0,
		"alt":   e.Modifiers()&tcell.ModAlt != 0,
		"shift": e.Modifiers()&tcell.ModShift != 0,
	}
}

func FindAncestors(root, target *widgets.Node) []*widgets.Node {
	if root == nil || target == nil || root == target {
		return nil
	}
	var path []*widgets.Node
	var dfs func(*widgets.Node) bool
	dfs = func(cur *widgets.Node) bool {
		if cur == target {
			return true
		}
		for _, child := range cur.Children {
			if child == nil {
				continue
			}
			if dfs(child) {
				path = append(path, cur)
				return true
			}
		}
		return false
	}
	dfs(root)
	return path
}

func BubbleAncestorKey(ctx *widgets.Context, scope, target *widgets.Node, e *tcell.EventKey) error {
	candidates := FindAncestors(scope, target)
	if target == nil {
		for node := range widgets.VisibleNodes(scope) {
			if node != scope {
				candidates = append(candidates, node)
			}
		}
	}
	for _, ancestor := range candidates {
		if widgets.Flag(ancestor, "hidden") {
			continue
		}
		if km, ok := ancestor.Props["keymap"].(map[string]any); ok {
			keys := make([]string, 0, len(km))
			for k := range km {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, pattern := range keys {
				if s, ok := km[pattern].(string); ok && s != "" && terminal.KeyMatches(pattern, e) {
					return ctx.Dispatch(core.OriginKeymap, ancestor.ID, s, keyEventPayload(ancestor.ID, ctx.Focus, e))
				}
			}
		}
	}
	return nil
}

func ScopeKeymapAction(root, scope *widgets.Node, keymap map[string]string, e *tcell.EventKey) string {
	if scope == root {
		combined := make(map[string]string, len(keymap))
		for k, v := range keymap {
			combined[k] = v
		}
		if rootKm, ok := root.Props["keymap"].(map[string]any); ok {
			for k, v := range rootKm {
				if s, ok := v.(string); ok && s != "" {
					if _, exists := combined[k]; !exists {
						combined[k] = s
					}
				}
			}
		}
		return MatchKeymapString(combined, e)
	}
	if scopeKm, ok := scope.Props["keymap"].(map[string]any); ok {
		return MatchKeymapAny(scopeKm, e)
	}
	return ""
}

func MatchKeymapString(km map[string]string, e *tcell.EventKey) string {
	if len(km) == 0 {
		return ""
	}
	keys := make([]string, 0, len(km))
	for k := range km {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, pattern := range keys {
		if act := km[pattern]; act != "" && terminal.KeyMatches(pattern, e) {
			return act
		}
	}
	return ""
}

func MatchKeymapAny(km map[string]any, e *tcell.EventKey) string {
	if len(km) == 0 {
		return ""
	}
	keys := make([]string, 0, len(km))
	for k := range km {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, pattern := range keys {
		if s, ok := km[pattern].(string); ok && s != "" && terminal.KeyMatches(pattern, e) {
			return s
		}
	}
	return ""
}

func EventArrowDir(e *tcell.EventKey) string {
	switch e.Key() {
	case tcell.KeyUp:
		return "up"
	case tcell.KeyDown:
		return "down"
	case tcell.KeyLeft:
		return "left"
	case tcell.KeyRight:
		return "right"
	default:
		return ""
	}
}

func IsCollectionEditing(ctx *widgets.Context, n *widgets.Node) bool {
	if n == nil || !collections.IsCollection(n) {
		return false
	}
	s := ctx.State[n.ID]
	return s != nil && s.Collection != nil && s.Collection.Editing
}
