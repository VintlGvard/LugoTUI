package runtime

import (
	"maps"
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/VintlGvard/LugoTUI/internal/widgets/primitives"
)

type nodeLocation struct {
	parent    string
	slot      int
	depth     int
	anonymous []int
}

type treeIndex struct {
	locations   map[string]nodeLocation
	boundIDs    map[string]struct{}
	textBytes   int
	anonymous   int
	hasOverlays bool
}

func nodeHasOverlay(n *widgets.Node) bool {
	return widgets.IsPortalNode(n) || widgets.Flag(n, "modal")
}

func indexCommittedTree(root *widgets.Node, size int) *treeIndex {
	idx := &treeIndex{locations: make(map[string]nodeLocation, size)}
	var visit func(*widgets.Node, nodeLocation)
	visit = func(n *widgets.Node, location nodeLocation) {
		parent := n.ID
		var anonymous []int
		if n.ID == "" {
			idx.anonymous++
			parent = location.parent
			anonymous = append(slices.Clone(location.anonymous), location.slot)
		} else {
			idx.locations[n.ID] = location
			if widgets.Str(n, "bind", "") != "" {
				if idx.boundIDs == nil {
					idx.boundIDs = make(map[string]struct{})
				}
				idx.boundIDs[n.ID] = struct{}{}
			}
		}
		if !idx.hasOverlays && nodeHasOverlay(n) {
			idx.hasOverlays = true
		}
		idx.textBytes += nodeTextBytes(n)
		for i, child := range n.Children {
			visit(child, nodeLocation{parent: parent, slot: i, depth: location.depth + 1, anonymous: anonymous})
		}
	}
	visit(root, nodeLocation{})
	return idx
}

func nodeTextBytes(n *widgets.Node) int {
	total := 0
	for key, value := range n.Props {
		_ = core.ValidateProp(n.ID, key, value, &total)
	}
	return total
}

type treeEdit struct {
	original       map[string]*widgets.Node
	nodes          map[string]*widgets.Node
	root           *widgets.Node
	index          treeIndex
	changed        map[string]bool
	copiedChildren map[*widgets.Node]bool
	ownedAnonymous map[*widgets.Node]bool
	ownsLocations  bool
	ownsBoundIDs   bool
}

func (e *treeEdit) setBoundID(id string, bound bool) {
	if bound {
		if _, ok := e.index.boundIDs[id]; ok {
			return
		}
		if !e.ownsBoundIDs {
			e.index.boundIDs = maps.Clone(e.index.boundIDs)
			e.ownsBoundIDs = true
		}
		if e.index.boundIDs == nil {
			e.index.boundIDs = make(map[string]struct{})
		}
		e.index.boundIDs[id] = struct{}{}
		return
	}
	if _, ok := e.index.boundIDs[id]; !ok {
		return
	}
	if !e.ownsBoundIDs {
		e.index.boundIDs = maps.Clone(e.index.boundIDs)
		e.ownsBoundIDs = true
	}
	delete(e.index.boundIDs, id)
}

func newTreeEdit(r *Runtime) treeEdit {
	index := r.treeIndex
	if index == nil {
		index = indexCommittedTree(r.Root, len(r.Nodes))
	}
	return treeEdit{
		original: r.Nodes, nodes: maps.Clone(r.Nodes), root: r.Root, index: *index,
		changed: make(map[string]bool), copiedChildren: make(map[*widgets.Node]bool),
	}
}

func (e *treeEdit) ownPath(id string) *widgets.Node {
	node := e.nodes[id]
	if node != e.original[id] {
		return node
	}
	copy := *node
	copy.Cache.InvalidateLayoutDigest()
	e.nodes[id] = &copy
	loc := e.index.locations[id]
	e.link(loc, &copy)
	return &copy
}

func (e *treeEdit) link(loc nodeLocation, child *widgets.Node) {
	var parent *widgets.Node
	if loc.parent != "" {
		parent = e.ownPath(loc.parent)
	}
	for _, slot := range loc.anonymous {
		parent = e.ownAnonymous(parent, slot)
	}
	e.setChild(parent, loc.slot, child)
}

func (e *treeEdit) ownAnonymous(parent *widgets.Node, slot int) *widgets.Node {
	node := e.root
	if parent != nil {
		node = parent.Children[slot]
	}
	if e.ownedAnonymous[node] {
		return node
	}
	copy := *node
	copy.Cache.InvalidateLayoutDigest()
	if e.ownedAnonymous == nil {
		e.ownedAnonymous = make(map[*widgets.Node]bool)
	}
	e.ownedAnonymous[&copy] = true
	e.setChild(parent, slot, &copy)
	return &copy
}

func (e *treeEdit) setChild(parent *widgets.Node, slot int, child *widgets.Node) {
	if parent == nil {
		e.root = child
		return
	}
	if !e.copiedChildren[parent] {
		parent.Children = slices.Clone(parent.Children)
		e.copiedChildren[parent] = true
	}
	parent.Children[slot] = child
}

func (e *treeEdit) patch(op widgets.Operation) bool {
	n := e.ownPath(op.ID)
	if !e.changed[op.ID] {
		n.Props = maps.Clone(n.Props)
		e.changed[op.ID] = true
	}
	n.Cache.ResetLineCache()
	for key, raw := range op.Props {
		value, err := core.CloneValue(raw)
		if err != nil {
			return false
		}
		if value == nil {
			delete(n.Props, key)
		} else {
			n.Props[key] = value
		}
	}
	return true
}

func (e *treeEdit) replace(op widgets.Operation, last bool) bool {
	if e.index.anonymous != 0 || widgets.CheckTreeShape(op.Tree) != nil {
		return false
	}
	if !e.ownsLocations {
		e.index.locations = maps.Clone(e.index.locations)
		e.ownsLocations = true
	}
	loc := e.index.locations[op.ID]
	if parent := e.nodes[loc.parent]; parent != nil && parent.Type == "toast_host" && op.Tree.Type != "toast" {
		return false
	}
	for node := range widgets.Ordered(e.nodes[op.ID]) {
		if len(node.InlineActions) != 0 {
			return false
		}
		delete(e.index.locations, node.ID)
		delete(e.nodes, node.ID)
		e.setBoundID(node.ID, false)
		e.changed[node.ID] = true
	}
	replacement := widgets.CloneNode(op.Tree)
	if sanitizeGoTreeProps(replacement) != nil {
		return false
	}
	if replacement.ID == "" {
		replacement.ID = op.ID
	}
	if !e.assignReplacementIDs(replacement, loc, last) {
		return false
	}
	var add func(*widgets.Node, nodeLocation) bool
	add = func(n *widgets.Node, at nodeLocation) bool {
		if n.ID == "" || e.nodes[n.ID] != nil || len(n.InlineActions) != 0 || at.depth > core.MaxDepth ||
			len(e.nodes) >= core.MaxNodes {
			return false
		}
		if old := e.original[n.ID]; n.Type == "custom" && old != nil && old.Type == n.Type {
			n.Cache.CustomCursorX, n.Cache.CustomCursorY = old.Cache.CustomCursorX, old.Cache.CustomCursorY
			n.Cache.CustomCursorSet = old.Cache.CustomCursorSet
		}
		e.nodes[n.ID] = n
		e.index.locations[n.ID] = at
		e.setBoundID(n.ID, widgets.Str(n, "bind", "") != "")
		if !e.index.hasOverlays && nodeHasOverlay(n) {
			e.index.hasOverlays = true
		}
		e.changed[n.ID] = true
		for i, child := range n.Children {
			if !add(child, nodeLocation{parent: n.ID, slot: i, depth: at.depth + 1}) {
				return false
			}
		}
		return true
	}
	if !add(replacement, loc) {
		return false
	}
	e.link(loc, replacement)
	return true
}

func (e *treeEdit) assignReplacementIDs(root *widgets.Node, loc nodeLocation, last bool) bool {
	var used map[string]bool
	for node := range widgets.Ordered(root) {
		if node.ID == "" {
			if !last {
				return false
			}
			used = make(map[string]bool, len(e.nodes))
			break
		}
	}
	if used == nil {
		return true
	}
	for id := range e.nodes {
		used[id] = true
	}
	for node := range widgets.Ordered(root) {
		if node.ID != "" {
			used[node.ID] = true
		}
	}
	var assign func(*widgets.Node, string, int)
	assign = func(node *widgets.Node, parent string, slot int) {
		if node.ID == "" {
			node.ID = core.FormatGeneratedID(parent, node.Type, node.Props, slot, used)
		}
		for i, child := range node.Children {
			assign(child, node.ID, i)
		}
	}
	assign(root, loc.parent, loc.slot)
	return true
}

func validateEditedNode(n *widgets.Node) (int, bool) {
	if n.Type == core.SlotType && widgets.ValidateSlotNode(n) != nil {
		return 0, false
	}
	if n.Type == "split" && widgets.ValidateSplit(n) != nil {
		return 0, false
	}
	if (n.Type == "toast" || n.Type == "toast_host") && widgets.ValidateToastNode(n) != nil {
		return 0, false
	}
	if n.Type == "tooltip" && widgets.ValidateTooltip(n) != nil {
		return 0, false
	}
	if len(n.ID) > core.MaxIDBytes || !core.IsKnownComponentType(n.Type) {
		return 0, false
	}
	textBytes := 0
	for key, value := range n.Props {
		if err := core.ValidateProp(n.ID, key, value, &textBytes); err != nil {
			return 0, false
		}
	}
	return textBytes, collections.Validate(n) == nil && primitives.Validate(n) == nil && editors.Validate(n) == nil
}

func (r *Runtime) tryCommitCow(staged []widgets.Operation) bool {
	if r.Root == nil || r.inlineActionsDirty {
		return false
	}
	edit := newTreeEdit(r)
	for i, op := range staged {
		if n := edit.nodes[op.ID]; n == nil || op.Err != nil || widgets.IsSelectPopup(n) {
			return false
		}
		if op.Replace {
			if !edit.replace(op, i == len(staged)-1) {
				return false
			}
		} else if !edit.patch(op) {
			return false
		}
	}
	candidate := *r
	candidate.Root, candidate.Nodes = edit.root, edit.nodes
	candidate.State = maps.Clone(r.State)
	candidate.Data = maps.Clone(r.Data)
	candidate.focusStack = slices.Clone(r.focusStack)
	for id := range edit.changed {
		if old := r.Nodes[id]; old != nil {
			edit.index.textBytes -= nodeTextBytes(old)
		}
		next := edit.nodes[id]
		if next == nil {
			delete(candidate.State, id)
			continue
		}
		if len(next.InlineActions) != 0 && bindNodeInline(next, nil) != nil {
			return false
		}
		if !widgets.HasAnchor(next) {
			next.Cache.AnchorUnresolved = false
		}
		candidate.inspectNodeFeatures(next)
		if !edit.index.hasOverlays && nodeHasOverlay(next) {
			edit.index.hasOverlays = true
		}
		edit.setBoundID(id, widgets.Str(next, "bind", "") != "")
		textBytes, valid := validateEditedNode(next)
		if !valid || candidate.validateNodeActions(next) != nil {
			return false
		}
		edit.index.textBytes += textBytes
	}
	if edit.index.textBytes > core.MaxText || !candidate.validateEditedFeatures(r) {
		return false
	}
	if candidate.needsFocusLayout() && candidate.layoutSizeKnown && (!candidate.inAction || candidate.focusLifecycle.hasAuto) {
		return false
	}
	for id := range edit.changed {
		if n := candidate.Nodes[id]; n != nil {
			if !candidate.restoreEditedWidget(r, n, true) {
				return false
			}
		}
	}
	for id := range edit.index.boundIDs {
		if !edit.changed[id] {
			if n := candidate.Nodes[id]; n != nil {
				if !candidate.restoreEditedWidget(r, n, false) {
					return false
				}
			}
		}
	}
	if candidate.L != nil {
		for node := range widgets.Ordered(candidate.Root) {
			if !edit.changed[node.ID] && candidate.validateNodeActions(node) != nil {
				return false
			}
		}
		for _, action := range candidate.keymap {
			if !candidate.hasAction(action) {
				return false
			}
		}
	}
	if core.ValidateModel(candidate.Data) != nil {
		return false
	}
	candidate.treeIndex = &edit.index
	if !candidate.needsFocusLayout() || !candidate.layoutSizeKnown {
		candidate.reconcileTreeFocus(r)
	}
	candidate.layoutValid = false
	candidate.structureRev++
	candidate.Revision++
	*r = candidate
	return true
}

func (r *Runtime) validateEditedFeatures(previous *Runtime) bool {
	if previous.needsFocusLayout() || previous.hasVirtualLists || previous.focusLifecycle.hasAuto || previous.focusLifecycle.hasEvents {
		r.hasAnchors, r.hasCursorAnchors, r.hasVirtualLists = false, false, false
		r.hasTabs, r.hasTooltips = false, false
		r.focusLifecycle.hasAuto, r.focusLifecycle.hasEvents = false, false
		for node := range widgets.Ordered(r.Root) {
			r.inspectNodeFeatures(node)
		}
	}
	if r.hasAnchors {
		_, err := widgets.AnchorLinks(r.Root)
		return err == nil
	}
	return true
}

func (r *Runtime) restoreEditedWidget(previous *Runtime, n *widgets.Node, edited bool) bool {
	old := previous.Nodes[n.ID]
	current := previous.State[n.ID]
	if old == nil || old.Type != n.Type || current == nil {
		current = initialWidgetState(n)
	} else if edited {
		current = state.CloneWidgetState(current)
	}
	before := current.Value
	if prop := widgets.ControlProperty(n); prop != "" {
		current = widgets.ReconcileControl(n, prop, current)
		if key := widgets.Str(n, "bind", ""); key != "" && widgets.Str(old, "bind", "") != key {
			if _, exists := r.Data[key]; !exists {
				return false
			}
		}
	} else if key := widgets.Str(n, "bind", ""); key != "" {
		if value, ok := r.Data[key].(string); ok {
			if value != before {
				if current == previous.State[n.ID] {
					current = state.CloneWidgetState(current)
				}
				setBoundValue(current, value)
			}
		} else if _, exists := r.Data[key]; !exists {
			if old == nil || widgets.Str(old, "bind", "") != key {
				return false
			}
			if before != "" || current.Cursor != 0 || current.Anchor != -1 {
				if current == previous.State[n.ID] {
					current = state.CloneWidgetState(current)
				}
				setBoundValue(current, "")
			}
		}
	}
	if editors.ReconcileMarks(n, old, current) != nil {
		return false
	}
	if n.Type == "split" {
		current = widgets.ReconcileSplit(n, current)
	}
	r.State[n.ID] = current
	return true
}

func (r *Runtime) SetPrimitiveFlag(ctx *widgets.Context, id, key string, value bool, next state.PrimitiveState) func() {
	r.syncWidgetContext(ctx)
	oldRoot, oldNodes, oldIndex, oldState := r.Root, r.Nodes, r.treeIndex, r.State
	oldOverlay, oldLayoutValid := r.overlayIndex, r.layoutValid
	edit := newTreeEdit(r)
	node := edit.ownPath(id)
	node.Props = maps.Clone(node.Props)
	node.Props[key] = value
	states := maps.Clone(r.State)
	widget := state.CloneWidgetState(states[id])
	widget.Primitive = &next
	states[id] = widget
	r.Root, r.Nodes, r.treeIndex, r.State = edit.root, edit.nodes, &edit.index, states
	r.refreshWidgetContext(ctx)
	return func() {
		if r.Root == edit.root {
			r.Root, r.Nodes, r.treeIndex, r.State = oldRoot, oldNodes, oldIndex, oldState
			r.overlayIndex, r.layoutValid = oldOverlay, oldLayoutValid
			r.refreshWidgetContext(ctx)
		}
	}
}
