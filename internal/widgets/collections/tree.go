package collections

import (
	"fmt"
	"math"
	"strings"
	"unicode"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

const maxTreeItems = 10000

type treeEntry struct {
	value              map[string]any
	id, text           string
	parent, end, depth int
	expanded, lazy     bool
}

type treeData struct {
	source  []any
	nodes   []treeEntry
	invalid bool
}

type treeProjection struct {
	choices
	data      *treeData
	query     string
	expansion uint64
}

func validateTree(n *widgets.Node) error {
	for _, k := range []string{"open_char", "close_char"} {
		if v, ok := n.Props[k]; ok {
			s, ok := v.(string)
			if !ok || len(s) > 16 || strings.ContainsAny(s, "\r\n\t") {
				return fmt.Errorf("%s must be a short single-line string", k)
			}
		}
	}
	if v, ok := n.Props["branch_indent"]; ok {
		f, ok := core.FloatVal(v)
		if !ok || !core.Finite(f) || f < 0 || f > 32 || math.Trunc(f) != f {
			return fmt.Errorf("branch_indent must be an integer between 0 and 32")
		}
	}
	w := treeWalk{ids: make(map[string]bool), strict: true}
	return w.walk(n.Props["items"], -1, 0)
}

type treeWalk struct {
	ids    map[string]bool
	nodes  []treeEntry
	strict bool
}

func (w *treeWalk) walk(raw any, parent, depth int) error {
	if raw == nil {
		return nil
	}
	if empty, ok := raw.(map[string]any); ok && depth > 0 && len(empty) == 0 {
		return nil
	}
	items, ok := Array(raw)
	if !ok {
		return fmt.Errorf("tree items must be an array")
	}
	if depth > 32 {
		return fmt.Errorf("tree nesting exceeds 32")
	}
	for _, raw := range items {
		m, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("tree item must be an object")
		}
		if w.strict {
			if err := checkKeys(m, "id", "text", "children", "expanded", "lazy", "icon"); err != nil {
				return err
			}
		}
		id, label, err := w.validateItem(m)
		if err != nil {
			return err
		}
		index := len(w.nodes)
		if !w.strict {
			expanded, _ := m["expanded"].(bool)
			lazy, _ := m["lazy"].(bool)
			w.nodes = append(w.nodes, treeEntry{value: m, id: id, text: label, parent: parent, depth: depth, expanded: expanded, lazy: lazy})
		}
		if err := w.walk(m["children"], index, depth+1); err != nil {
			return err
		}
		if !w.strict {
			w.nodes[index].end = len(w.nodes)
		}
	}
	return nil
}

func (w *treeWalk) validateItem(m map[string]any) (string, string, error) {
	id, ok := m["id"].(string)
	if !ok || id == "" || w.ids[id] {
		return "", "", fmt.Errorf("tree item id must be unique nonempty string")
	}
	if len(w.ids) >= maxTreeItems {
		return "", "", fmt.Errorf("tree exceeds %d items", maxTreeItems)
	}
	w.ids[id] = true
	label, ok := m["text"].(string)
	if !ok {
		return "", "", fmt.Errorf("tree text must be string")
	}
	for _, key := range []string{"expanded", "lazy"} {
		if v, exists := m[key]; exists {
			if _, ok := v.(bool); !ok {
				return "", "", fmt.Errorf("tree %s must be boolean", key)
			}
		}
	}
	if v, exists := m["icon"]; exists {
		icon, ok := v.(string)
		if !ok || len(icon) > 64 || strings.ContainsFunc(icon, unicode.IsControl) {
			return "", "", fmt.Errorf("tree icon must be a short single-line string")
		}
	}
	return id, label, nil
}

func treeItems(ctx *widgets.Context, n *widgets.Node, c *state.CollectionState) *treeProjection {
	source := ctx.Items(n)
	query := ""
	var expansion uint64
	var data *treeData
	if c != nil {
		if widgets.Flag(n, "filterable") {
			query = c.Query
		}
		expansion = c.ExpandedVer
		if p, ok := c.Projection.(*treeProjection); ok && sameArray(p.data.source, source) {
			if p.query == query && (query != "" || p.expansion == expansion) {
				return p
			}
			data = p.data
		}
	}
	if data == nil {
		w := treeWalk{ids: make(map[string]bool, min(maxTreeItems, len(source))), nodes: make([]treeEntry, 0, min(maxTreeItems, len(source)))}
		data = &treeData{source: source}
		if err := w.walk(source, -1, 0); err != nil {
			data.invalid = true
		} else {
			data.nodes = w.nodes
		}
	}
	items := projectTree(data.nodes, c, query)
	p := &treeProjection{choices: indexChoices(items, len(items)), data: data, query: query, expansion: expansion}
	if c != nil {
		c.Projection = p
	}
	return p
}

func projectTree(nodes []treeEntry, c *state.CollectionState, query string) []Item {
	matches, count := treeMatches(nodes, query)
	if matches == nil {
		for i := 0; i < len(nodes); i = nodes[i].next(c, i) {
			count++
		}
	}
	items := make([]Item, 0, count)
	for i := 0; i < len(nodes); {
		entry := nodes[i]
		if matches != nil && !matches[i] {
			i = entry.end
			continue
		}
		items = append(items, Item{ID: entry.id, Text: entry.text, Value: entry.value, Depth: entry.depth,
			Index: len(items) + 1, Branch: entry.lazy || entry.end > i+1})
		if matches == nil {
			i = entry.next(c, i)
		} else {
			i++
		}
	}
	return items
}

func treeMatches(nodes []treeEntry, query string) ([]bool, int) {
	if query == "" || len(nodes) == 0 {
		return nil, 0
	}
	needle := []rune(strings.ToLower(query))
	matches, count := make([]bool, len(nodes)), 0
	for i := len(nodes) - 1; i >= 0; i-- {
		if !matches[i] {
			_, matches[i] = fuzzyScore(nodes[i].text, needle)
		}
		if matches[i] {
			count++
			if parent := nodes[i].parent; parent >= 0 {
				matches[parent] = true
			}
		}
	}
	return matches, count
}

func (node treeEntry) next(c *state.CollectionState, index int) int {
	if node.end > index+1 && treeExpansion(c, node.id, node.expanded) {
		return index + 1
	}
	return node.end
}

func treeNeedsChildren(it Item) bool {
	m, _ := it.Value.(map[string]any)
	lazy, _ := m["lazy"].(bool)
	children, _ := Array(m["children"])
	return lazy && len(children) == 0
}

func treeExpanded(c *state.CollectionState, it Item) bool {
	if !it.Branch {
		return false
	}
	m, _ := it.Value.(map[string]any)
	expanded, _ := m["expanded"].(bool)
	return treeExpansion(c, it.ID, expanded && !treeNeedsChildren(it))
}

func treeExpansion(c *state.CollectionState, id string, declared bool) bool {
	if c != nil {
		if expanded, ok := c.Expanded[id]; ok {
			return expanded
		}
	}
	return declared
}

func (p *treeProjection) hasChild(index int) bool {
	return index+1 < len(p.items) && p.items[index+1].Depth > p.items[index].Depth
}

func (p *treeProjection) filterOpen(index int) bool {
	return p.query != "" && p.hasChild(index)
}

func (p *treeProjection) parent(index int) int {
	if p.items[index].Depth == 0 {
		return -1
	}
	for i := index - 1; i >= 0; i-- {
		if p.items[i].Depth < p.items[index].Depth {
			return i
		}
	}
	return -1
}

func (p *treeProjection) setExpanded(c *state.CollectionState, id string, expanded bool) {
	if _, exists := c.Expanded[id]; !exists && len(c.Expanded) >= maxTreeItems {
		old := c.Expanded
		c.Expanded = make(map[string]bool)
		for _, node := range p.data.nodes {
			if value, ok := old[node.id]; ok {
				c.Expanded[node.id] = value
			}
		}
	}
	if _, exists := c.Expanded[id]; exists || len(c.Expanded) < maxTreeItems {
		c.SetExpanded(id, expanded)
	}
}

func treeBody(n *widgets.Node, cr core.Rect) core.Rect {
	if widgets.Flag(n, "filterable") && cr.H > 0 {
		cr.Y++
		cr.H--
	}
	return cr
}
