package input

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/gdamore/tcell/v2"
)

type Options struct {
	Focus          *State
	Keymap         map[string]string
	CompiledKeymap *CompiledKeymap
	Chord          *ChordState
	SpatialNav     bool
	CloseModal     func(id string) error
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
		"meta":  e.Modifiers()&tcell.ModMeta != 0,
		"super": e.Modifiers()&(tcell.ModMeta|tcell.ModHyper) != 0,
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
	_, err := dispatchAncestorKey(ctx, scope, target, e)
	return err
}

func dispatchAncestorKey(ctx *widgets.Context, scope, target *widgets.Node, e *tcell.EventKey) (bool, error) {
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
			if act := MatchKeymapAny(km, e); act != "" {
				return true, ctx.Dispatch(core.OriginKeymap, ancestor.ID, act, keyEventPayload(ancestor.ID, ctx.Focus, e))
			}
		}
	}
	return false, nil
}

func mapHasChords(km map[string]any) bool {
	for pattern := range km {
		if len(splitChordTokens(pattern)) > 1 {
			return true
		}
	}
	return false
}

func scopeKeymapForChord(root, scope *widgets.Node, opts Options) *CompiledKeymap {
	if scope == root {
		rootKm, _ := root.Props["keymap"].(map[string]any)
		if len(rootKm) == 0 {
			if opts.CompiledKeymap != nil {
				return opts.CompiledKeymap
			}
			leader := ""
			if opts.Chord != nil {
				leader = opts.Chord.Leader
			}
			return CompileKeymapStringWithLeader(opts.Keymap, leader)
		}
		combined := make(map[string]string, len(opts.Keymap)+len(rootKm))
		for k, v := range opts.Keymap {
			combined[k] = v
		}
		for k, v := range rootKm {
			if s, ok := v.(string); ok && s != "" {
				if _, exists := combined[k]; !exists {
					combined[k] = s
				}
			}
		}
		leader := ""
		if opts.Chord != nil {
			leader = opts.Chord.Leader
		}
		return CompileKeymapStringWithLeader(combined, leader)
	}
	if scopeKm, ok := scope.Props["keymap"].(map[string]any); ok {
		leader := ""
		if opts.Chord != nil {
			leader = opts.Chord.Leader
		}
		return CompileKeymapAnyWithLeader(scopeKm, leader)
	}
	return nil
}

func ScopeKeymapAction(root, scope *widgets.Node, keymap map[string]string, e *tcell.EventKey) string {
	return scopeKeymapAction(root, scope, keymap, nil, e)
}

func scopeKeymapAction(root, scope *widgets.Node, keymap map[string]string, compiled *CompiledKeymap, e *tcell.EventKey) string {
	if scope == root {
		var bestKey, bestAct string
		matched := false
		if compiled != nil {
			if k, act, ok := compiled.MatchWithPattern(e); ok {
				bestKey, bestAct, matched = k, act, true
			}
		} else {
			for k, act := range keymap {
				if act == "" || (matched && k >= bestKey) {
					continue
				}
				if terminal.KeyMatches(k, e) {
					bestKey, bestAct, matched = k, act, true
				}
			}
		}
		if rootKm, ok := root.Props["keymap"].(map[string]any); ok {
			for k, v := range rootKm {
				act, ok := v.(string)
				if !ok || act == "" || (matched && k >= bestKey) {
					continue
				}
				if _, exists := keymap[k]; exists {
					continue
				}
				if terminal.KeyMatches(k, e) {
					bestKey, bestAct, matched = k, act, true
				}
			}
		}
		return bestAct
	}
	if scopeKm, ok := scope.Props["keymap"].(map[string]any); ok {
		return MatchKeymapAny(scopeKm, e)
	}
	return ""
}

func MatchKeymapString(km map[string]string, e *tcell.EventKey) string {
	if len(km) == 0 || e == nil {
		return ""
	}
	var bestKey, bestAct string
	matched := false
	for pattern, act := range km {
		if act == "" || (matched && pattern >= bestKey) {
			continue
		}
		if terminal.KeyMatches(pattern, e) {
			bestKey = pattern
			bestAct = act
			matched = true
		}
	}
	return bestAct
}

func MatchKeymapAny(km map[string]any, e *tcell.EventKey) string {
	if len(km) == 0 || e == nil {
		return ""
	}
	var bestKey, bestAct string
	matched := false
	for pattern, raw := range km {
		act, ok := raw.(string)
		if !ok || act == "" || (matched && pattern >= bestKey) {
			continue
		}
		if terminal.KeyMatches(pattern, e) {
			bestKey = pattern
			bestAct = act
			matched = true
		}
	}
	return bestAct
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
