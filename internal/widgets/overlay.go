package widgets

type OverlayEntry struct {
	Node     *Node
	Layer    int
	ZIndex   float64
	Preorder int
	Modal    bool
	Portal   bool
}

type OverlayIndex struct {
	Root         *Node
	Rev          uint64
	ScrollDigest uint64
	Entries      []OverlayEntry
	Modals       []OverlayEntry
	portals      map[*Node]struct{}
}

func BuildOverlayIndex(root *Node, rev, scrollDigest uint64) *OverlayIndex {
	idx := &OverlayIndex{
		Root:         root,
		Rev:          rev,
		ScrollDigest: scrollDigest,
	}
	if root == nil || Flag(root, "hidden") {
		return idx
	}
	idx.Entries = []OverlayEntry{
		{
			Node:     root,
			Layer:    0,
			ZIndex:   0,
			Preorder: 0,
			Modal:    Flag(root, "modal"),
			Portal:   false,
		},
	}
	preorder := 0
	var walk func(*Node)
	walk = func(n *Node) {
		if n == nil || Flag(n, "hidden") {
			return
		}
		if Flag(n, "modal") {
			idx.Modals = append(idx.Modals, OverlayEntry{
				Node:     n,
				Layer:    0,
				ZIndex:   Num(n, "z_index", 0),
				Preorder: preorder,
				Modal:    true,
				Portal:   false,
			})
		}
		preorder++
		for _, c := range SortedChildren(n) {
			walk(c)
		}
	}
	walk(root)
	return idx
}

func ResolveOverlayIndex(ctx *Context) *OverlayIndex {
	if ctx == nil || ctx.Root == nil {
		return nil
	}
	if ctx.Overlays != nil && ctx.Overlays.Root == ctx.Root && ctx.Overlays.Rev == ctx.Revision {
		return ctx.Overlays
	}
	return BuildOverlayIndex(ctx.Root, ctx.Revision, 0)
}

func (idx *OverlayIndex) Matches(root *Node, rev, scrollDigest uint64) bool {
	return idx != nil && idx.Root == root && idx.Rev == rev && idx.ScrollDigest == scrollDigest
}

func (idx *OverlayIndex) IsPortal(n *Node) bool {
	if idx == nil || n == nil || len(idx.portals) == 0 {
		return false
	}
	_, ok := idx.portals[n]
	return ok
}

func (idx *OverlayIndex) ActiveModal() *Node {
	if idx == nil || len(idx.Modals) == 0 {
		return nil
	}
	return idx.Modals[len(idx.Modals)-1].Node
}

func (idx *OverlayIndex) ActiveModalID() string {
	if m := idx.ActiveModal(); m != nil {
		return m.ID
	}
	return ""
}

func (idx *OverlayIndex) ActiveScope() *Node {
	if idx == nil || idx.Root == nil {
		return nil
	}
	if m := idx.ActiveModal(); m != nil {
		return m
	}
	return idx.Root
}

func (idx *OverlayIndex) InScope(target *Node) bool {
	if idx == nil || idx.Root == nil || target == nil {
		return false
	}
	modal := idx.ActiveModal()
	if modal == nil {
		return true
	}
	return NodeInSubtree(modal, target)
}

func NodeInSubtree(root, target *Node) bool {
	if root == nil || target == nil {
		return false
	}
	if root == target {
		return true
	}
	for _, c := range root.Children {
		if NodeInSubtree(c, target) {
			return true
		}
	}
	return false
}
