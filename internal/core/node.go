package core

import "maps"

type Node struct {
	Type, ID      string
	Props         map[string]any
	Children      []*Node
	Rect, Clip    Rect
	InlineActions map[string]any
	PasteFn       func(text string) bool
	Instance      Instance
}

type Operation struct {
	ID      string
	Props   map[string]any
	Tree    *Node
	Replace bool
}

func (n *Node) SetID(id string) *Node {
	n.ID = id
	return n
}

func (n *Node) Prop(key string, val any) *Node {
	if n.Props == nil {
		n.Props = make(map[string]any)
	}
	n.Props[key] = val
	return n
}

func (n *Node) PropsMap(props map[string]any) *Node {
	if n.Props == nil {
		n.Props = make(map[string]any, len(props))
	}
	maps.Copy(n.Props, props)
	return n
}

func (n *Node) Add(children ...*Node) *Node {
	for _, c := range children {
		if c != nil {
			n.Children = append(n.Children, c)
		}
	}
	return n
}

func (n *Node) When(cond bool, fn func(*Node)) *Node {
	if cond && fn != nil {
		fn(n)
	}
	return n
}
