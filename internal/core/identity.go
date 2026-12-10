package core

import (
	"fmt"
	"unicode/utf8"
)

func FindNode(root *Node, id string) *Node {
	if root == nil || id == "" {
		return nil
	}
	if root.ID == id {
		return root
	}
	for _, c := range root.Children {
		if found := FindNode(c, id); found != nil {
			return found
		}
	}
	return nil
}

func ScopedID(scope, key string) string {
	if scope == "" {
		return key
	}
	if key == "" {
		return scope
	}
	return scope + "." + key
}

func truncateUTF8Suffix(s string, maxBytes int) string {
	if len(s) <= maxBytes || maxBytes <= 0 {
		return s
	}
	start := len(s) - maxBytes
	for start < len(s) && !utf8.RuneStart(s[start]) {
		start++
	}
	return s[start:]
}

func FormatGeneratedID(parentID, nodeType string, props map[string]any, idx int, used map[string]bool) string {
	return ReserveGeneratedID(GeneratedIDBase(parentID, nodeType, props, idx), used)
}

func GeneratedIDBase(parentID, nodeType string, props map[string]any, idx int) string {
	base := "root"
	if parentID != "" {
		suffix := fmt.Sprintf("%s_%d", nodeType, idx)
		if props != nil {
			if b, ok := props["bind"].(string); ok && b != "" {
				suffix = nodeType + "_" + b
			} else if act, ok := props["on_click"].(string); ok && act != "" {
				suffix = nodeType + "_" + act
			}
		}
		base = parentID + "." + suffix
	}
	const maxBaseBytes = MaxIDBytes - 12
	if len(base) > maxBaseBytes {
		base = truncateUTF8Suffix(base, maxBaseBytes)
	}
	return base
}

func ReserveGeneratedID(base string, used map[string]bool) string {
	candidate := base
	for seq := 2; used[candidate]; seq++ {
		candidate = fmt.Sprintf("%s_%d", base, seq)
	}
	used[candidate] = true
	return candidate
}

func ScopeNode(n *Node, scope string) *Node {
	if n == nil || scope == "" {
		return n
	}
	if n.ID != "" {
		n.ID = ScopedID(scope, n.ID)
	}
	for _, c := range n.Children {
		ScopeNode(c, scope)
	}
	return n
}

func AutoAssignIDs(root *Node) {
	if root == nil {
		return
	}
	used := map[string]bool{}
	seenCollect := map[*Node]bool{}
	var collect func(*Node, int)
	collect = func(n *Node, depth int) {
		if n == nil || depth > MaxDepth || seenCollect[n] {
			return
		}
		seenCollect[n] = true
		if n.ID != "" {
			used[n.ID] = true
		}
		for _, c := range n.Children {
			collect(c, depth+1)
		}
	}
	collect(root, 0)

	seenAssign := map[*Node]bool{}
	var assign func(*Node, string, int, int)
	assign = func(n *Node, parentID string, idx int, depth int) {
		if n == nil || depth > MaxDepth || seenAssign[n] {
			return
		}
		seenAssign[n] = true
		if n.Props == nil {
			n.Props = map[string]any{}
		}
		if n.ID == "" {
			n.ID = FormatGeneratedID(parentID, n.Type, n.Props, idx, used)
		}
		for i, c := range n.Children {
			assign(c, n.ID, i, depth+1)
		}
	}
	assign(root, "", 0, 0)
}
