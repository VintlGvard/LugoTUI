package widgets

import (
	"errors"
	"fmt"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

const RenderItemKey = "render_item"

type ItemRenderer struct {
	Render func(index, width int) *Node
}

func VirtualList(count int, renderer ...func(index, width int) *Node) *Node {
	n := NewNode("virtual_list").Count(count)
	if len(renderer) != 0 {
		n.RenderItem(renderer[0])
	}
	return n
}

func (n *Node) RenderItem(fn func(index, width int) *Node) *Node {
	if fn == nil {
		delete(n.InlineActions, RenderItemKey)
		return n
	}
	if n.InlineActions == nil {
		n.InlineActions = make(map[string]any)
	}
	n.InlineActions[RenderItemKey] = &ItemRenderer{Render: fn}
	return n
}

func (n *Node) Count(count int) *Node         { return n.Prop("count", count) }
func (n *Node) EstimateHeight(h int) *Node    { return n.Prop("estimate_height", h) }
func (n *Node) Overscan(rows int) *Node       { return n.Prop("overscan", rows) }
func (n *Node) ItemVersion(version int) *Node { return n.Prop("item_version", version) }

func VirtualItems(n *Node, data map[string]any) ([]any, int, error) {
	raw, hasItems := n.Props["items"]
	if source := Str(n, "source", ""); source != "" {
		raw, hasItems = data[source], true
	}
	if !hasItems {
		return nil, int(Num(n, "count", 0)), nil
	}
	if raw == nil {
		return nil, 0, nil
	}
	if m, ok := raw.(map[string]any); ok && len(m) == 0 {
		return nil, 0, nil
	}
	items, ok := raw.([]any)
	if !ok {
		return nil, 0, errors.New("virtual list items must be an array")
	}
	if len(items) > core.MaxVirtualItems {
		return nil, 0, fmt.Errorf("virtual list exceeds %d items", core.MaxVirtualItems)
	}
	return items, len(items), nil
}

func VirtualItemID(item any) (string, error) {
	switch v := item.(type) {
	case string:
		return "", nil
	case map[string]any:
		id, ok := v["id"].(string)
		if !ok || id == "" || len(id) > core.MaxIDBytes {
			return "", errors.New("virtual list record requires a nonempty id of at most 128 bytes")
		}
		if label, hasText := v["text"]; hasText {
			if _, ok := label.(string); !ok {
				return "", errors.New("virtual list record text must be a string")
			}
		}
		return id, nil
	default:
		return "", errors.New("virtual list item must be a string or object")
	}
}

func IndexVirtualIDs(items []any) (map[string]int, error) {
	var ids map[string]int
	for i, item := range items {
		id, err := VirtualItemID(item)
		if err != nil {
			return nil, fmt.Errorf("items[%d]: %w", i+1, err)
		}
		if id == "" {
			continue
		}
		if ids == nil {
			ids = make(map[string]int, len(items))
		}
		if _, ok := ids[id]; ok {
			return nil, fmt.Errorf("duplicate virtual list item id %q", id)
		}
		ids[id] = i
	}
	return ids, nil
}

func ValidateVirtualList(n *Node) error {
	if len(n.Children) != 0 {
		return errors.New("virtual list uses items or render_item, not children")
	}
	if Num(n, "item_height", 0) > core.MaxVirtualItemHeight {
		return fmt.Errorf("item_height exceeds %d", core.MaxVirtualItemHeight)
	}
	if raw, ok := n.Props["items"]; ok {
		items, _ := raw.([]any)
		if len(items) > core.MaxVirtualItems {
			return fmt.Errorf("virtual list exceeds %d items", core.MaxVirtualItems)
		}
		if _, err := IndexVirtualIDs(items); err != nil {
			return err
		}
		if size, err := core.EstimateBytes(items); err != nil || size > core.MaxText {
			return errors.New("virtual list items exceed the 1 MiB data budget or contain an unsupported value")
		}
	}
	return nil
}
