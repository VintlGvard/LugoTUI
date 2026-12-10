package collections

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

type listProjection struct {
	choices
	source        []any
	query         string
	stride, count int
}

func validateListItems(value any) error {
	items, ok := Array(value)
	if !ok {
		return fmt.Errorf("list items must be an array")
	}
	if len(items) > 10000 {
		return fmt.Errorf("list exceeds 10000 items")
	}
	for _, item := range items {
		if _, ok := item.(string); ok {
			continue
		}
		fields, ok := item.(map[string]any)
		if !ok {
			return fmt.Errorf("list item must be text or object")
		}
		if err := validateListFields(fields); err != nil {
			return err
		}
	}
	return nil
}

func validateListFields(m map[string]any) error {
	if _, ok := m["text"].(string); !ok {
		return fmt.Errorf("list item text must be string")
	}
	for key, value := range m {
		switch key {
		case "id", "description", "detail", "group", "path", "permissions":
			if _, ok := value.(string); !ok {
				return fmt.Errorf("list item %s must be string", key)
			}
		case "disabled", "is_dir":
			if _, ok := value.(bool); !ok {
				return fmt.Errorf("list item %s must be boolean", key)
			}
		case "boost":
			if f, ok := core.FloatVal(value); !ok || !core.Finite(f) {
				return fmt.Errorf("list item boost must be a finite number")
			}
		case "size":
			if _, ok := value.(string); !ok {
				if f, ok := core.FloatVal(value); !ok || !core.Finite(f) || f < 0 {
					return fmt.Errorf("list item size must be string or non-negative number")
				}
			}
		case "search_terms":
			if !validListTerms(value) {
				return fmt.Errorf("list item search_terms must be an array of strings")
			}
		case "text", "value":
		default:
			return fmt.Errorf("unknown collection field %q", key)
		}
	}
	return nil
}

func validListTerms(value any) bool {
	switch terms := value.(type) {
	case []string:
		return true
	case []any:
		for _, term := range terms {
			if _, ok := term.(string); !ok {
				return false
			}
		}
		return true
	case map[string]any:
		return len(terms) == 0
	}
	return false
}

type rankedItem struct {
	index int
	score float64
}

func listItems(ctx *widgets.Context, n *widgets.Node, c *state.CollectionState) *listProjection {
	source := ctx.Items(n)
	if c == nil {
		return buildListProjection(source, "")
	}
	if p, ok := c.Projection.(*listProjection); ok && p.query == c.Query && sameArray(p.source, source) {
		return p
	}
	p := buildListProjection(source, c.Query)
	c.Projection = p
	return p
}

func buildListProjection(source []any, query string) *listProjection {
	rows := make([]Item, 0, min(10000, len(source)))
	var ranks []rankedItem
	if query != "" {
		ranks = make([]rankedItem, 0, cap(rows))
	}
	grouped := false
	stride := 1
	needle := []rune(strings.ToLower(query))
	for i, raw := range source[:min(10000, len(source))] {
		item, fields := readListItem(raw, i+1)
		score, ok := rankListItem(item, fields, needle)
		if !ok {
			continue
		}
		if query != "" {
			ranks = append(ranks, rankedItem{len(rows), score})
		}
		rows = append(rows, item)
		grouped = grouped || item.Group != ""
		if item.Description != "" {
			stride = 2
		}
	}
	if query != "" {
		slices.SortStableFunc(ranks, func(a, b rankedItem) int { return cmp.Compare(a.score, b.score) })
	}
	return &listProjection{choices: indexChoices(orderListItems(rows, ranks, grouped), 0), source: source, query: query, stride: stride, count: len(rows)}
}

func readListItem(raw any, index int) (Item, map[string]any) {
	label, description := Label(raw)
	it := Item{Text: label, Description: description, Value: raw, Index: index}
	fields, ok := raw.(map[string]any)
	if !ok {
		if _, ok := raw.(string); !ok {
			it.Text = fmt.Sprint(raw)
		}
		return it, nil
	}
	it.ID, _ = fields["id"].(string)
	it.Detail, _ = fields["detail"].(string)
	it.Group, _ = fields["group"].(string)
	it.Disabled, _ = fields["disabled"].(bool)
	return it, fields
}

func rankListItem(item Item, fields map[string]any, needle []rune) (float64, bool) {
	if len(needle) == 0 {
		return 0, true
	}
	best, matched := fuzzyScore(item.Text, needle)
	match := func(term string) {
		if score, ok := fuzzyScore(term, needle); ok && (!matched || score < best) {
			best, matched = score, true
		}
	}
	if item.Description != "" {
		match(item.Text + " " + item.Description)
	}
	switch terms := fields["search_terms"].(type) {
	case []string:
		for _, term := range terms {
			match(term)
		}
	case []any:
		for _, v := range terms {
			if term, ok := v.(string); ok {
				match(term)
			}
		}
	}
	boost, _ := core.FloatVal(fields["boost"])
	if !core.Finite(boost) {
		boost = 0
	}
	return float64(best) - boost, matched
}

func orderListItems(rows []Item, ranks []rankedItem, grouped bool) []Item {
	if !grouped && len(ranks) == 0 {
		return rows
	}
	index := func(i int) int {
		if len(ranks) != 0 {
			return ranks[i].index
		}
		return i
	}
	if !grouped {
		items := make([]Item, len(rows))
		for i := range rows {
			items[i] = rows[index(i)]
		}
		return items
	}
	groups := make(map[string][]int)
	order := make([]string, 0)
	for i := range rows {
		pos := index(i)
		group := rows[pos].Group
		if _, exists := groups[group]; !exists {
			order = append(order, group)
		}
		groups[group] = append(groups[group], pos)
	}
	items := make([]Item, 0, len(rows)+len(groups))
	for _, group := range order {
		if group != "" {
			items = append(items, Item{Text: group, Header: true})
		}
		for _, pos := range groups[group] {
			items = append(items, rows[pos])
		}
	}
	return items
}

func listEvent(n *widgets.Node, it Item) map[string]any {
	value := it.Value
	if fields, ok := value.(map[string]any); ok {
		if v, present := fields["value"]; present {
			value = v
		}
	}
	return choicePayload(n, it, value)
}

func listFilterable(n *widgets.Node) bool {
	return widgets.Flag(n, "filterable") || widgets.Flag(n, "always_filter")
}

func listUnavailable(n *widgets.Node) bool {
	return widgets.Flag(n, "loading") || widgets.Str(n, "error_text", "") != ""
}

func listMessage(n *widgets.Node, count int) string {
	if msg := widgets.Str(n, "error_text", ""); msg != "" {
		return msg
	}
	if widgets.Flag(n, "loading") {
		return "Loading…"
	}
	if count == 0 {
		fallback := ""
		if widgets.Flag(n, "always_filter") {
			fallback = "No items"
		}
		return widgets.Str(n, "empty_text", fallback)
	}
	return ""
}
