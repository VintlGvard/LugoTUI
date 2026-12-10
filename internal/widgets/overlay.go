package widgets

import (
	"cmp"
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

type OverlayEntry struct {
	Node     *Node
	Layer    int
	ZIndex   float64
	Preorder int
	Modal    bool
	Portal   bool
}

type modalRecord struct {
	node      *Node
	entryRoot *Node
	layer     int
	zIndex    float64
	preorder  int
	portal    bool
}

type OverlayIndex struct {
	Root            *Node
	Rev             uint64
	ScrollDigest    uint64
	Entries         []OverlayEntry
	Modals          []OverlayEntry
	portals         map[*Node]struct{}
	activeModalIdx  int
	activeModalNode *Node
}

func NodeLayer(n *Node) (core.Layer, int, bool) {
	if n == nil || n.Props == nil {
		return "", 0, false
	}
	raw, ok := n.Props["layer"]
	if !ok || raw == nil {
		return "", 0, false
	}
	var s string
	switch v := raw.(type) {
	case core.Layer:
		s = string(v)
	case string:
		s = v
	default:
		return "", 0, false
	}
	if s == "" {
		return "", 0, false
	}
	rank, valid := core.LayerRank(s)
	if !valid {
		return "", 0, false
	}
	return core.Layer(s), rank, true
}

func IsPortalNode(n *Node) bool {
	if n == nil {
		return false
	}
	if Flag(n, "portal") {
		return true
	}
	_, _, hasLayer := NodeLayer(n)
	return hasLayer
}

func BuildOverlayIndex(root *Node, rev, scrollDigest uint64) *OverlayIndex {
	idx := &OverlayIndex{
		Root:           root,
		Rev:            rev,
		ScrollDigest:   scrollDigest,
		activeModalIdx: -1,
	}
	if root == nil || Flag(root, "hidden") {
		return idx
	}
	rootLayer := 0
	if _, rank, hasLayer := NodeLayer(root); hasLayer {
		rootLayer = rank
	}
	idx.Entries = []OverlayEntry{
		{
			Node:     root,
			Layer:    rootLayer,
			ZIndex:   Num(root, "z_index", 0),
			Preorder: 0,
			Modal:    Flag(root, "modal"),
			Portal:   false,
		},
	}
	var promoted []OverlayEntry
	var modals []modalRecord
	preorder := 0
	var walk func(n *Node, curEntryRoot *Node, curLayer int, curZ float64, inPortal bool)
	walk = func(n *Node, curEntryRoot *Node, curLayer int, curZ float64, inPortal bool) {
		if n == nil || Flag(n, "hidden") {
			return
		}
		myPreorder := preorder
		preorder++

		entryRoot := curEntryRoot
		layer := curLayer
		z := curZ
		portal := inPortal

		if n != root && IsPortalNode(n) {
			layerRank := 0
			if _, rank, hasLayer := NodeLayer(n); hasLayer {
				layerRank = rank
			}
			nz := Num(n, "z_index", 0)
			entry := OverlayEntry{
				Node:     n,
				Layer:    layerRank,
				ZIndex:   nz,
				Preorder: myPreorder,
				Modal:    Flag(n, "modal"),
				Portal:   true,
			}
			promoted = append(promoted, entry)
			if idx.portals == nil {
				idx.portals = map[*Node]struct{}{}
			}
			idx.portals[n] = struct{}{}
			entryRoot = n
			layer = layerRank
			z = nz
			portal = true
		}

		if Flag(n, "modal") {
			modals = append(modals, modalRecord{
				node:      n,
				entryRoot: entryRoot,
				layer:     layer,
				zIndex:    z,
				preorder:  myPreorder,
				portal:    portal,
			})
		}

		for _, c := range SortedChildren(n) {
			walk(c, entryRoot, layer, z, portal)
		}
	}
	walk(root, root, rootLayer, Num(root, "z_index", 0), false)

	if len(promoted) > 0 {
		slices.SortStableFunc(promoted, func(a, b OverlayEntry) int {
			if c := cmp.Compare(a.Layer, b.Layer); c != 0 {
				return c
			}
			if c := cmp.Compare(a.ZIndex, b.ZIndex); c != 0 {
				return c
			}
			return cmp.Compare(a.Preorder, b.Preorder)
		})
		idx.Entries = append(idx.Entries, promoted...)
	}

	if len(modals) > 0 {
		slices.SortStableFunc(modals, func(a, b modalRecord) int {
			if c := cmp.Compare(a.layer, b.layer); c != 0 {
				return c
			}
			if a.portal != b.portal {
				if a.portal {
					return 1
				}
				return -1
			}
			if a.portal {
				if c := cmp.Compare(a.zIndex, b.zIndex); c != 0 {
					return c
				}
			}
			return cmp.Compare(a.preorder, b.preorder)
		})
		idx.Modals = make([]OverlayEntry, len(modals))
		for i, m := range modals {
			idx.Modals[i] = OverlayEntry{
				Node:     m.node,
				Layer:    m.layer,
				ZIndex:   m.zIndex,
				Preorder: m.preorder,
				Modal:    true,
				Portal:   m.portal,
			}
		}
		top := modals[len(modals)-1]
		idx.activeModalNode = top.node
		for i, e := range idx.Entries {
			if e.Node == top.entryRoot {
				idx.activeModalIdx = i
				break
			}
		}
	}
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
	if idx == nil {
		return nil
	}
	return idx.activeModalNode
}

func (idx *OverlayIndex) ActiveModalEntryIndex() int {
	if idx == nil {
		return -1
	}
	return idx.activeModalIdx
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
	return idx.nodeInEntry(modal, target)
}

func (idx *OverlayIndex) IsMouseReachable(target *Node) bool {
	if idx == nil || idx.Root == nil || target == nil {
		return false
	}
	modal := idx.ActiveModal()
	if modal == nil {
		for i := len(idx.Entries) - 1; i >= 0; i-- {
			if idx.nodeInEntry(idx.Entries[i].Node, target) {
				return true
			}
		}
		return false
	}
	if idx.nodeInEntry(modal, target) {
		return true
	}
	if idx.activeModalIdx >= 0 {
		for i := len(idx.Entries) - 1; i > idx.activeModalIdx; i-- {
			if idx.nodeInEntry(idx.Entries[i].Node, target) {
				return true
			}
		}
	}
	return false
}

func (idx *OverlayIndex) nodeInEntry(entryRoot, target *Node) bool {
	var walk func(*Node) bool
	walk = func(n *Node) bool {
		if n == nil || Flag(n, "hidden") {
			return false
		}
		if n != entryRoot && idx.IsPortal(n) {
			return false
		}
		if n == target {
			return true
		}
		for _, c := range n.Children {
			if walk(c) {
				return true
			}
		}
		return false
	}
	return walk(entryRoot)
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
