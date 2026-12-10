package runtime

import (
	"errors"
	"fmt"
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func commitReference(r *Runtime, staged []widgets.Operation) error {
	if len(staged) == 0 {
		return nil
	}
	root := widgets.CloneNode(r.Root)
	origins := map[*widgets.Node]int{}
	properties := map[*widgets.Node]map[string]int{}
	operationError := func(err error) error {
		var detail *core.NodeError
		if errors.As(err, &detail) {
			nodeRef, _ := detail.NodeRef.(*widgets.Node)
			i := origins[nodeRef]
			if p := properties[nodeRef]; p != nil && p[detail.Property] != 0 {
				i = p[detail.Property]
			}
			if i == 0 && (nodeRef != nil || detail.NodeID != "") {
				targetID := detail.NodeID
				if nodeRef != nil {
					targetID = nodeRef.ID
				}
				for node, origin := range origins {
					if node.ID == targetID && origin > i {
						i = origin
					}
				}
			}
			if i != 0 {
				return fmt.Errorf("operations[%d]: %w", i, err)
			}
		}
		return err
	}
	hasReplacement := false
	for i, op := range staged {
		n := widgets.FindNode(root, op.ID)
		if n == nil {
			return fmt.Errorf("operations[%d]: unknown id %q", i+1, op.ID)
		}
		if op.Replace {
			hasReplacement = true
			if err := widgets.CheckTreeShape(op.Tree); err != nil {
				return fmt.Errorf("operations[%d]: %w", i+1, err)
			}
			var replace func(**widgets.Node)
			replace = func(p **widgets.Node) {
				if (*p).ID == op.ID {
					clonedSub := widgets.CloneNode(op.Tree)
					if clonedSub.ID == "" {
						clonedSub.ID = op.ID
					}
					for node := range widgets.Ordered(clonedSub) {
						origins[node] = i + 1
					}
					*p = clonedSub
					return
				}
				for idx := range (*p).Children {
					replace(&(*p).Children[idx])
				}
			}
			replace(&root)
		} else {
			if properties[n] == nil {
				properties[n] = map[string]int{}
			}
			for k, v := range op.Props {
				cloned, err := core.CloneValue(v)
				if err != nil {
					return fmt.Errorf("operations[%d]: %s: %w", i+1, k, err)
				}
				if cloned == nil {
					delete(n.Props, k)
				} else {
					n.Props[k] = cloned
				}
				properties[n][k] = i + 1
			}
		}
	}
	if hasReplacement {
		widgets.AutoAssignIDs(root)
	}
	candidate := *r
	candidate.GoActions = cloneGoActions(r.GoActions)
	candidate.focusStack = slices.Clone(r.focusStack)
	if err := candidate.bindInlineActions(root); err != nil {
		return operationError(err)
	}
	if err := sanitizeGoTreeProps(root); err != nil {
		return operationError(err)
	}
	ids, err := validateTree(root)
	if err != nil {
		return operationError(err)
	}
	candidate.Root = root
	if err := candidate.validateActions(); err != nil {
		return operationError(err)
	}
	candidate.Nodes = ids
	candidate.State = map[string]*state.WidgetState{}
	candidate.Data = state.CloneData(r.Data)
	if err := candidate.restore(r); err != nil {
		return operationError(err)
	}
	if err := core.ValidateModel(candidate.Data); err != nil {
		return err
	}
	candidate.reconcileTreeFocus(r)
	candidate.layoutValid = false
	candidate.structureRev++
	candidate.Revision++
	*r = candidate
	return nil
}
