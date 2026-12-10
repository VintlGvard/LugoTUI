package core

import (
	"cmp"
	"errors"
	"iter"
	"maps"
	"slices"
)

func CheckTreeShape(root *Node) error {
	count := 0
	var walk func(*Node, int) error
	walk = func(n *Node, depth int) error {
		if n == nil {
			return errors.New("nil node")
		}
		count++
		if count > MaxNodes || depth > MaxDepth {
			return errors.New("tree exceeds limits")
		}
		for _, child := range n.Children {
			if err := walk(child, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(root, 0)
}

func CloneProps(props map[string]any) map[string]any {
	if len(props) == 0 {
		return make(map[string]any)
	}
	out := make(map[string]any, len(props))
	for k, val := range props {
		if cloned, err := CloneValue(val); err == nil {
			out[k] = cloned
		} else if m, ok := val.(map[string]any); ok {
			out[k] = maps.Clone(m)
		} else {
			out[k] = val
		}
	}
	return out
}

func CloneNode(n *Node) *Node {
	if n == nil {
		return nil
	}
	c := *n
	c.Instance.ResetLineCache()
	c.Instance.InvalidateLayoutDigest()
	c.Props = CloneProps(n.Props)
	c.InlineActions = maps.Clone(n.InlineActions)
	c.Children = make([]*Node, len(n.Children))
	for i, ch := range n.Children {
		c.Children[i] = CloneNode(ch)
	}
	return &c
}

func SortedChildren(n *Node) []*Node {
	if n == nil {
		return nil
	}
	compare := func(a, b *Node) int {
		return cmp.Compare(Num(a, "z_index", 0), Num(b, "z_index", 0))
	}
	if slices.IsSortedFunc(n.Children, compare) {
		return n.Children
	}
	children := slices.Clone(n.Children)
	slices.SortStableFunc(children, compare)
	return children
}

func Ordered(n *Node) iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		if n == nil {
			return
		}
		var walk func(*Node) bool
		walk = func(n *Node) bool {
			if n == nil {
				return true
			}
			if !yield(n) {
				return false
			}
			for _, child := range n.Children {
				if !walk(child) {
					return false
				}
			}
			return true
		}
		walk(n)
	}
}

func VisibleNodes(n *Node) iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		if n == nil {
			return
		}
		var walk func(*Node) bool
		walk = func(n *Node) bool {
			if n == nil || Flag(n, "hidden") {
				return true
			}
			if !yield(n) {
				return false
			}
			for _, child := range SortedChildren(n) {
				if !walk(child) {
					return false
				}
			}
			return true
		}
		walk(n)
	}
}
