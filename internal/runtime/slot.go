package runtime

import (
	"errors"
	"fmt"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

type slotMount struct {
	node  *widgets.Node
	name  string
	depth int
}

func (r *Runtime) resolveSlots(root *widgets.Node, reuse bool) error {
	var mounts []slotMount
	var visit func(*widgets.Node, int) error
	seen := map[string]bool{}
	remaining := core.MaxNodes
	visit = func(n *widgets.Node, depth int) error {
		remaining--
		if remaining < 0 || depth > core.MaxDepth {
			return errors.New("tree exceeds limits")
		}
		if n.Type == core.SlotType {
			name, ok := core.SlotName(n.ID)
			if !ok {
				return slotError(n, errors.New("invalid slot ID"))
			}
			if seen[n.ID] {
				return slotError(n, fmt.Errorf("duplicate slot %q", name))
			}
			seen[n.ID] = true
			if len(n.Children) == 0 {
				if r.slotBuilders[name] == nil {
					return slotError(n, fmt.Errorf("unknown slot %q", name))
				}
				mounts = append(mounts, slotMount{node: n, name: name, depth: depth})
			}
		}
		for _, child := range n.Children {
			if err := visit(child, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(root, 0); err != nil || len(mounts) == 0 {
		return err
	}
	for _, mount := range mounts {
		child, err := r.slotSubtree(mount, reuse)
		if err != nil {
			return slotError(mount.node, err)
		}
		count, err := widgets.CheckTreeBudget(child, mount.depth+1, remaining)
		if err != nil {
			return slotError(mount.node, err)
		}
		remaining -= count
		for node := range widgets.Ordered(child) {
			if node.Type == core.SlotType || node.Type == memoMarker {
				return slotError(mount.node, errors.New("Go slot subtree cannot contain slot or memo declarations"))
			}
		}
		mount.node.Children = []*widgets.Node{widgets.CloneNode(child)}
	}
	if !reuse {
		ids := make(map[string]bool, core.MaxNodes-remaining)
		for n := range widgets.Ordered(root) {
			if n.ID != "" {
				ids[n.ID] = true
			}
		}
		for _, mount := range mounts {
			widgets.AssignSubtreeIDs(mount.node.Children[0], mount.node.ID, ids)
		}
	}
	return nil
}

func slotError(n *widgets.Node, err error) error {
	return &core.NodeError{NodeID: n.ID, NodeType: n.Type, NodeRef: n, Err: err}
}

func (r *Runtime) slotSubtree(mount slotMount, reuse bool) (node *widgets.Node, err error) {
	if old := r.Nodes[mount.node.ID]; reuse && old != nil && old.Type == core.SlotType && len(old.Children) == 1 {
		return old.Children[0], nil
	}
	readsViewport, inRender := r.readsViewport, r.inRender
	r.inRender, r.buildingSlot = true, true
	defer func() {
		r.inRender, r.buildingSlot = inRender, false
		r.readsViewport = readsViewport
		if fault := recover(); fault != nil {
			err = fmt.Errorf("Go slot %q builder panicked: %v", mount.name, fault)
		}
	}()
	node = r.slotBuilders[mount.name](r)
	if node == nil {
		return nil, fmt.Errorf("Go slot %q returned nil", mount.name)
	}
	return node, nil
}

func (r *Runtime) BuildingSlot() bool { return r.buildingSlot }

const inlineActionPrefix = "__inline:"

func (r *Runtime) privateSlotAction(name string) bool {
	return len(r.slotBuilders) != 0 && strings.HasPrefix(name, inlineActionPrefix)
}
