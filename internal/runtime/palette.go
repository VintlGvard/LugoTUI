package runtime

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/primitives"
)

type paletteKey struct {
	registry           *core.KeyBindingRegistry
	bindings, revision uint64
	handlers           int
	hostActions        bool
}

type paletteProjection struct {
	key   paletteKey
	items []any
}

func (r *Runtime) PaletteItems(n *widgets.Node) []any {
	key := paletteKey{r.keyBindings, r.keyBindings.Version(), r.Revision, len(r.GoActions), r.AllowHostActions}
	if cached, ok := n.Cache.LinesCacheData.(*paletteProjection); ok && cached.key == key {
		return cached.items
	}
	bindings := r.paletteBindings(n)
	items := make([]any, 0, len(bindings))
	seen := make(map[string]struct{}, len(bindings))
	for _, b := range bindings {
		if b.Action == "" {
			continue
		}
		if _, ok := seen[b.Action]; ok {
			continue
		}
		seen[b.Action] = struct{}{}
		label := b.Description
		if label == "" {
			label = b.Action
		}
		shortcuts := strings.Join(b.Keys, " / ")
		items = append(items, map[string]any{
			"id": b.Action, "text": label, "group": b.Category,
			"detail": shortcuts, "search_terms": []string{b.Action, b.Category, shortcuts},
			"disabled": !b.Enabled || !r.hasAction(b.Action),
		})
	}
	n.Cache.LinesCacheData = &paletteProjection{key, items}
	return items
}

func (r *Runtime) paletteBindings(n *widgets.Node) []core.KeyBinding {
	raw, explicit := n.Props["keys"].([]any)
	if !explicit {
		return r.keyBindings.First(256)
	}
	bindings := make([]core.KeyBinding, 0, len(raw))
	for _, v := range raw {
		m, _ := v.(map[string]any)
		keys, _ := primitives.Strings(m["keys"])
		enabled, hasEnabled := m["enabled"].(bool)
		bindings = append(bindings, core.KeyBinding{
			Keys: keys, Action: core.StrMap(m, "action", ""), Description: core.StrMap(m, "help", ""),
			Category: core.StrMap(m, "category", ""), Enabled: !hasEnabled || enabled,
		})
	}
	return bindings
}
