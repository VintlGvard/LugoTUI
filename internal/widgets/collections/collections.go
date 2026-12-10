package collections

import (
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func IsCollection(n *widgets.Node) bool {
	return n.Type == "table" || n.Type == "viewport" || n.Type == "tree" || n.Type == "filepicker" || n.Type == "list"
}

func State(ctx *widgets.Context, n *widgets.Node) (*state.WidgetState, *state.CollectionState) {
	if ctx.State == nil {
		ctx.State = map[string]*state.WidgetState{}
	}
	s := ctx.State[n.ID]
	if s == nil {
		s = &state.WidgetState{Anchor: -1}
		ctx.State[n.ID] = s
	}
	if s.Collection == nil {
		query := widgets.Str(n, "query", "")
		s.Collection = &state.CollectionState{Query: query, DeclaredQuery: query}
	} else if n.Type == "list" {
		c := s.Collection
		if query := widgets.Str(n, "query", ""); query != c.DeclaredQuery {
			c.DeclaredQuery, c.Query = query, query
			p := listItems(ctx, n, c)
			p.choose(s, c, matchOrFirst(p.choices, c.ChoiceID))
			s.Scroll = 0
		}
	}
	return s, s.Collection
}

func Array(v any) ([]any, bool) {
	if v == nil {
		return nil, true
	}
	a, ok := v.([]any)
	return a, ok
}

func Number(v any) (int, bool) {
	f, ok := core.FloatVal(v)
	if !ok {
		return 0, false
	}
	return int(f), !math.IsNaN(f) && !math.IsInf(f, 0) && f >= 1 && f <= core.MaxText && math.Trunc(f) == f
}

func checkKeys(m map[string]any, keys ...string) error {
	for k := range m {
		found := false
		for _, allowed := range keys {
			if k == allowed {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("unknown collection field %q", k)
		}
	}
	return nil
}

func validateNodeProps(n *widgets.Node) error {
	for _, k := range []string{"columns", "rows", "show_header"} {
		if _, ok := n.Props[k]; ok && n.Type != "table" {
			return fmt.Errorf("%s requires table", k)
		}
	}
	for _, k := range []string{"highlights", "soft_wrap", "show_line_numbers"} {
		if _, ok := n.Props[k]; ok && n.Type != "viewport" {
			return fmt.Errorf("%s requires viewport", k)
		}
	}
	for _, k := range []string{"open_char", "close_char", "branch_indent"} {
		if _, ok := n.Props[k]; ok && n.Type != "tree" {
			return fmt.Errorf("%s requires tree", k)
		}
	}
	for _, k := range []string{"allowed_extensions", "file_allowed", "dir_allowed", "show_size", "show_permissions", "show_hidden", "current_dir", "path", "show_icons", "on_navigate"} {
		if _, ok := n.Props[k]; ok && n.Type != "filepicker" {
			return fmt.Errorf("%s requires filepicker", k)
		}
	}
	for _, k := range []string{"filterable", "query", "page_size", "show_title", "show_status", "show_help", "show_pagination", "multi_select", "item_height"} {
		if _, ok := n.Props[k]; ok && n.Type != "list" && n.Type != "filepicker" && n.Type != "table" && n.Type != "tree" {
			return fmt.Errorf("%s requires collection", k)
		}
	}
	return nil
}

func Validate(n *widgets.Node) error {
	if err := validateNodeProps(n); err != nil {
		return err
	}
	if !IsCollection(n) {
		return nil
	}
	size, err := core.EstimateBytes(n.Props)
	if err != nil {
		return fmt.Errorf("collection data: %w", err)
	}
	if size > core.MaxText {
		return fmt.Errorf("collection data exceeds 1 MiB")
	}
	for _, k := range []string{"soft_wrap", "show_header", "filterable", "show_title", "show_status", "show_help", "show_pagination", "show_hidden", "file_allowed", "dir_allowed", "show_size", "show_permissions", "show_line_numbers"} {
		if v, ok := n.Props[k]; ok {
			if _, ok := v.(bool); !ok {
				return fmt.Errorf("%s must be boolean", k)
			}
		}
	}
	if v, ok := n.Props["page_size"]; ok {
		if _, ok := Number(v); !ok {
			return fmt.Errorf("page_size must be a positive integer")
		}
	}
	if v, ok := n.Props["query"]; ok {
		if _, ok := v.(string); !ok {
			return fmt.Errorf("query must be string")
		}
	}
	if v, ok := n.Props["allowed_extensions"]; ok {
		a, ok := Array(v)
		if !ok {
			return fmt.Errorf("allowed_extensions must be an array")
		}
		for _, v := range a {
			if _, ok := v.(string); !ok {
				return fmt.Errorf("allowed_extensions must contain strings")
			}
		}
	}
	switch n.Type {
	case "list":
		return validateListItems(n.Props["items"])
	case "table":
		cols, ok := Array(n.Props["columns"])
		if !ok || len(cols) == 0 {
			return fmt.Errorf("table columns must be a nonempty array")
		}
		for _, v := range cols {
			m, ok := v.(map[string]any)
			if !ok {
				return fmt.Errorf("table column must be an object")
			}
			if err := checkKeys(m, "title", "width", "align"); err != nil {
				return err
			}
			if _, ok := m["title"].(string); !ok {
				return fmt.Errorf("table column title must be string")
			}
			if _, ok := Number(m["width"]); !ok {
				return fmt.Errorf("table column width must be a positive integer")
			}
			if a, ok := m["align"]; ok {
				if as, ok := a.(string); !ok || (as != "left" && as != "right" && as != "center") {
					return fmt.Errorf("table column align must be left, right, or center")
				}
			}
		}
		rows, ok := Array(n.Props["rows"])
		if !ok {
			return fmt.Errorf("table rows must be an array")
		}
		for _, v := range rows {
			row, ok := Array(v)
			if !ok || len(row) != len(cols) {
				return fmt.Errorf("table row must have %d cells", len(cols))
			}
			for _, cell := range row {
				if _, ok := cell.(string); ok {
					continue
				}
				cm, ok := cell.(map[string]any)
				if !ok {
					return fmt.Errorf("table cells must be strings or cell objects")
				}
				if err := checkKeys(cm, "text", "fg", "bg", "align", "bold"); err != nil {
					return err
				}
				if _, ok := cm["text"].(string); !ok {
					return fmt.Errorf("table cell text must be string")
				}
				if a, ok := cm["align"]; ok {
					if as, ok := a.(string); !ok || (as != "left" && as != "right" && as != "center") {
						return fmt.Errorf("table cell align must be left, right, or center")
					}
				}
				if fg, ok := cm["fg"]; ok {
					if _, ok := fg.(string); !ok {
						return fmt.Errorf("table cell fg must be string")
					}
				}
				if bg, ok := cm["bg"]; ok {
					if _, ok := bg.(string); !ok {
						return fmt.Errorf("table cell bg must be string")
					}
				}
				if bold, ok := cm["bold"]; ok {
					if _, ok := bold.(bool); !ok {
						return fmt.Errorf("table cell bold must be boolean")
					}
				}
			}
		}
	case "viewport":
		if v, ok := n.Props["text"]; ok {
			if _, ok := v.(string); !ok {
				return fmt.Errorf("viewport text must be string")
			}
		}
		a, ok := Array(n.Props["highlights"])
		if !ok {
			return fmt.Errorf("highlights must be an array")
		}
		for _, v := range a {
			m, ok := v.(map[string]any)
			if !ok {
				return fmt.Errorf("highlight must be an object")
			}
			if err := checkKeys(m, "start", "end"); err != nil {
				return err
			}
			start, ok := Number(m["start"])
			end, ok2 := Number(m["end"])
			if !ok || !ok2 || end < start {
				return fmt.Errorf("highlight start/end must be ordered positive integers")
			}
		}
	case "tree":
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
		count := 0
		ids := map[string]bool{}
		var walk func(any, int) error
		walk = func(v any, depth int) error {
			if depth > 32 {
				return fmt.Errorf("tree nesting exceeds 32")
			}
			a, ok := Array(v)
			if !ok {
				return fmt.Errorf("tree items must be an array")
			}
			for _, v := range a {
				count++
				if count > 10000 {
					return fmt.Errorf("tree exceeds 10000 items")
				}
				m, ok := v.(map[string]any)
				if !ok {
					return fmt.Errorf("tree item must be an object")
				}
				if err := checkKeys(m, "id", "text", "children", "expanded"); err != nil {
					return err
				}
				id, ok := m["id"].(string)
				if !ok || id == "" || ids[id] {
					return fmt.Errorf("tree item id must be unique nonempty string")
				}
				ids[id] = true
				if _, ok := m["text"].(string); !ok {
					return fmt.Errorf("tree text must be string")
				}
				if v, ok := m["expanded"]; ok {
					if _, ok := v.(bool); !ok {
						return fmt.Errorf("tree expanded must be boolean")
					}
				}
				if err := walk(m["children"], depth+1); err != nil {
					return err
				}
			}
			return nil
		}
		return walk(n.Props["items"], 0)
	default:
		a, ok := Array(n.Props["items"])
		if !ok {
			return fmt.Errorf("collection items must be an array")
		}
		if len(a) > 10000 {
			return fmt.Errorf("collection exceeds 10000 items")
		}
		for _, v := range a {
			if _, ok := v.(string); ok && n.Type != "filepicker" {
				continue
			}
			m, ok := v.(map[string]any)
			if !ok {
				return fmt.Errorf("collection item must be text or object")
			}
			if err := checkKeys(m, "id", "text", "description", "path", "is_dir", "size", "permissions"); err != nil {
				return err
			}
			if _, ok := m["text"].(string); !ok {
				return fmt.Errorf("collection item text must be string")
			}
			for _, k := range []string{"id", "description", "path", "permissions"} {
				if v, ok := m[k]; ok {
					if _, ok := v.(string); !ok {
						return fmt.Errorf("item %s must be string", k)
					}
				}
			}
			if v, ok := m["is_dir"]; ok {
				if _, ok := v.(bool); !ok {
					return fmt.Errorf("item is_dir must be boolean")
				}
			}
			if sz, ok := m["size"]; ok {
				if _, ok := sz.(string); !ok {
					if f, ok := core.FloatVal(sz); !ok || !core.Finite(f) || f < 0 {
						return fmt.Errorf("item size must be string or non-negative number")
					}
				}
			}
			if n.Type == "filepicker" {
				if _, ok := m["path"].(string); !ok {
					return fmt.Errorf("file entry path must be string")
				}
			}
		}
	}
	return nil
}

type Item struct {
	Text, Description, ID, Path string
	Detail, Group               string
	Size, Permissions           string
	Value                       any
	Index, Depth                int
	Branch, Dir                 bool
	Header, Disabled            bool
}

func Label(v any) (string, string) {
	if m, ok := v.(map[string]any); ok {
		t, _ := m["text"].(string)
		d, _ := m["description"].(string)
		return t, d
	}
	s, _ := v.(string)
	return s, ""
}

func FuzzyScore(haystack, query string) (int, bool) {
	return fuzzyScore(haystack, []rune(strings.ToLower(query)))
}

func fuzzyScore(haystack string, needle []rune) (int, bool) {
	if len(needle) == 0 {
		return 0, true
	}
	pos, score, last, matched := 0, 0, -2, 0
	wordStart := true
	for _, r := range haystack {
		if unicode.ToLower(r) == needle[matched] {
			score += pos
			if pos == last+1 {
				score -= 8
			}
			if wordStart {
				score -= 5
			}
			last = pos
			matched++
			if matched == len(needle) {
				return score, true
			}
		}
		wordStart = unicode.IsSpace(r) || r == '/' || r == '_' || r == '-'
		pos++
	}
	return 0, false
}

func FormatFileSize(b int64) string {
	if b < 1024 {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(1024), 0
	for n := b / 1024; n >= 1024; n /= 1024 {
		div *= 1024
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

type itemsCache struct {
	rev         uint64
	nodeType    string
	nodeID      string
	query       string
	expandedVer uint64
	showHidden  bool
	items       []Item
}

func Items(ctx *widgets.Context, n *widgets.Node, c *state.CollectionState) []Item {
	if n.Type == "list" {
		return listItems(ctx, n, c).items
	}
	showHidden := widgets.Flag(n, "show_hidden")
	if c != nil {
		if cache, ok := c.ItemsCache.(*itemsCache); ok &&
			cache.rev == ctx.Revision &&
			cache.nodeType == n.Type &&
			cache.nodeID == n.ID &&
			cache.query == c.Query &&
			cache.expandedVer == c.ExpandedVer &&
			cache.showHidden == showHidden {
			return cache.items
		}
	}
	out := buildItems(ctx, n, c, showHidden)
	if c != nil {
		c.ItemsCache = &itemsCache{
			rev:         ctx.Revision,
			nodeType:    n.Type,
			nodeID:      n.ID,
			query:       c.Query,
			expandedVer: c.ExpandedVer,
			showHidden:  showHidden,
			items:       out,
		}
	}
	return out
}

func buildItems(ctx *widgets.Context, n *widgets.Node, c *state.CollectionState, showHidden bool) []Item {
	values := ctx.Items(n)
	if n.Type == "table" && widgets.Str(n, "source", "") == "" {
		values, _ = Array(n.Props["rows"])
	}
	out := []Item{}
	if n.Type == "tree" {
		index := 0
		var walk func([]any, int)
		walk = func(a []any, depth int) {
			if depth > 32 || index > 10000 {
				return
			}
			for _, v := range a {
				m, ok := v.(map[string]any)
				if !ok {
					continue
				}
				index++
				txt, _ := m["text"].(string)
				id, _ := m["id"].(string)
				kids, _ := Array(m["children"])
				out = append(out, Item{Text: txt, ID: id, Value: v, Index: index, Depth: depth, Branch: len(kids) > 0})
				expanded, exists := c.Expanded[id]
				if !exists {
					expanded, _ = m["expanded"].(bool)
				}
				if expanded {
					walk(kids, depth+1)
				}
			}
		}
		walk(values, 0)
		return out
	}
	for i, v := range values {
		txt, description := Label(v)
		it := Item{Text: txt, Description: description, Value: v, Index: i + 1}
		if m, ok := v.(map[string]any); ok {
			it.ID, _ = m["id"].(string)
			it.Path, _ = m["path"].(string)
			it.Dir, _ = m["is_dir"].(bool)
			it.Permissions, _ = m["permissions"].(string)
			if sz, ok := m["size"]; ok {
				if f, ok := core.FloatVal(sz); ok {
					it.Size = FormatFileSize(int64(f))
				} else if s, ok := sz.(string); ok {
					it.Size = s
				}
			}
		}
		if n.Type == "filepicker" && !showHidden {
			base := filepath.Base(it.Path)
			if base != "." && base != ".." && strings.HasPrefix(base, ".") {
				continue
			}
		}
		out = append(out, it)
	}
	if c.Query != "" && n.Type == "filepicker" {
		type ranked struct {
			item  Item
			score int
		}
		matches := []ranked{}
		for _, it := range out {
			if score, ok := FuzzyScore(it.Text+" "+it.Description, c.Query); ok {
				matches = append(matches, ranked{it, score})
			}
		}
		sort.SliceStable(matches, func(i, j int) bool { return matches[i].score < matches[j].score })
		out = nil
		for _, m := range matches {
			out = append(out, m.item)
		}
	}
	return out
}

func Option(n *widgets.Node, key string, def bool) bool {
	v, ok := n.Props[key].(bool)
	if !ok {
		return def
	}
	return v
}

func PageSize(n *widgets.Node, cr core.Rect) int {
	v, ok := Number(n.Props["page_size"])
	if ok {
		return v
	}
	return max(1, cr.H)
}

func VisiblePage(n *widgets.Node, body core.Rect, stride int) int {
	return min(PageSize(n, body), max(1, body.H/stride))
}

func Body(n *widgets.Node, cr core.Rect) core.Rect {
	if n.Type == "list" {
		return listRegions(n, cr).body
	}
	if n.Type == "table" {
		if Option(n, "show_header", true) {
			cr.Y++
			cr.H = max(0, cr.H-1)
		}
		return cr
	}
	if n.Type == "filepicker" {
		if Option(n, "show_title", true) && widgets.Str(n, "title", "") != "" {
			cr.Y++
			cr.H = max(0, cr.H-1)
		}
		if widgets.Flag(n, "filterable") || n.Type == "filepicker" {
			cr.Y++
			cr.H = max(0, cr.H-1)
		}
		for _, key := range []string{"show_status", "show_help", "show_pagination"} {
			if Option(n, key, true) {
				cr.H = max(0, cr.H-1)
			}
		}
	}
	return cr
}

func Stride(n *widgets.Node, items []Item) int {
	if n.Type == "list" {
		for _, it := range items {
			if it.Description != "" {
				return 2
			}
		}
	}
	return 1
}

func Clamp(s *state.WidgetState, count int) { s.Selected = max(0, min(s.Selected, count-1)) }

func Reveal(s *state.WidgetState, count, page int) {
	Clamp(s, count)
	if s.Selected < s.Scroll {
		s.Scroll = s.Selected
	}
	if s.Selected >= s.Scroll+page {
		s.Scroll = s.Selected - page + 1
	}
	s.Scroll = max(0, min(s.Scroll, max(0, count-page)))
}

func Expanded(c *state.CollectionState, it Item) bool {
	v, ok := c.Expanded[it.ID]
	if !ok {
		m, _ := it.Value.(map[string]any)
		v, _ = m["expanded"].(bool)
	}
	return v
}

func FileAllowed(n *widgets.Node, it Item) bool {
	if it.Dir {
		return Option(n, "dir_allowed", false)
	}
	if !Option(n, "file_allowed", true) {
		return false
	}
	a, _ := Array(n.Props["allowed_extensions"])
	if len(a) == 0 {
		return true
	}
	for _, v := range a {
		ext, _ := v.(string)
		if strings.EqualFold(filepath.Ext(it.Path), ext) {
			return true
		}
	}
	return false
}

func EventPayload(n *widgets.Node, index int, value any) map[string]any {
	if cloned, err := core.CloneValue(value); err == nil {
		value = cloned
	}
	return map[string]any{"id": n.ID, "index": index, "value": value}
}

func Activate(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, items []Item) error {
	if len(items) == 0 {
		return nil
	}
	Clamp(s, len(items))
	it := items[s.Selected]
	if n.Type == "filepicker" {
		if it.Dir {
			return ctx.Dispatch(core.OriginWidget, n.ID, widgets.Str(n, "on_navigate", ""), map[string]any{"id": n.ID, "path": it.Path})
		}
		if !FileAllowed(n, it) {
			return nil
		}
	}
	return ctx.Dispatch(core.OriginWidget, n.ID, widgets.Str(n, "on_select", ""), EventPayload(n, it.Index, it.Value))
}
