package runtime

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/VintlGvard/LugoTUI/internal/widgets/primitives"
)

type memoPlan struct {
	source        *widgets.Node
	explicitIDs   []string
	steps         []memoStep
	count, height int
}

type memoStep struct {
	node                    *widgets.Node
	parentID                string
	parentStep, slot, depth int
}

type memoID struct {
	base, id string
}

type memoInline struct {
	name string
	fn   GoActionFunc
}

type memoEntry struct {
	plan      *memoPlan
	root      *widgets.Node
	ids       []memoID
	parentID  string
	slot      int
	nodes     []*widgets.Node
	inline    []memoInline
	features  treeFeatures
	textBytes int
}

type memoTree struct {
	drafts            map[string]*memoPlan
	previous, entries map[string]*memoEntry
	previousRuntime   *Runtime
	keys              []string
	ids               map[string]bool
	count             int
}

func (t *memoTree) reserveExplicitIDs(plan *memoPlan, depth, nesting int) error {
	t.count += plan.count
	if t.count > core.MaxNodes || depth+plan.height > core.MaxDepth || nesting > core.MaxDepth {
		return errors.New("tree exceeds limits")
	}
	for _, id := range plan.explicitIDs {
		if t.ids[id] {
			return fmt.Errorf("duplicate id %q", id)
		}
		t.ids[id] = true
	}
	for _, step := range plan.steps {
		if step.node.Type != memoMarker {
			continue
		}
		key := step.node.ID
		if _, exists := t.entries[key]; exists {
			return fmt.Errorf("duplicate memo key %q", key)
		}
		if len(t.entries) >= core.MaxNodes {
			return errors.New("memo tree exceeds limits")
		}
		t.entries[key] = nil
		t.keys = append(t.keys, key)
		part := t.drafts[key]
		if part == nil {
			part = t.previous[key].plan
		}
		if err := t.reserveExplicitIDs(part, depth+step.depth, nesting+1); err != nil {
			return err
		}
	}
	return nil
}

func (t *memoTree) resolve(plan *memoPlan, old *memoEntry, parentID string, slot int) (*memoEntry, error) {
	var ids []memoID
	ownedIDs, rebuild := old == nil, old == nil
	if old == nil {
		ids = make([]memoID, len(plan.steps))
	} else {
		ids = old.ids
	}
	for i, step := range plan.steps {
		parent, index := step.parentID, step.slot
		if step.depth == 0 {
			parent, index = parentID, slot
		} else if step.parentStep >= 0 {
			parent = ids[step.parentStep].id
		}
		if step.node.Type == memoMarker {
			key := step.node.ID
			before := t.previous[key]
			part, err := t.resolveMemo(key, before, parent, index)
			if err != nil {
				return nil, err
			}
			t.entries[key] = part
			rebuild = rebuild || part != before
			continue
		}
		base := ids[i].base
		if old == nil || step.depth == 0 && (parent != old.parentID || index != old.slot) ||
			step.parentStep >= 0 && parent != old.ids[step.parentStep].id {
			base = core.GeneratedIDBase(parent, step.node.Type, step.node.Props, index)
		}
		id := core.ReserveGeneratedID(base, t.ids)
		if next := (memoID{base, id}); next != ids[i] {
			if !ownedIDs {
				ids = slices.Clone(ids)
				ownedIDs = true
			}
			ids[i] = next
			rebuild = true
		}
	}
	if !rebuild {
		return old, nil
	}
	entry := &memoEntry{plan: plan, ids: ids, parentID: parentID, slot: slot, nodes: make([]*widgets.Node, 0, plan.count)}
	cursor := 0
	root, err := t.materialize(entry, plan.source, &cursor)
	if err != nil {
		return nil, err
	}
	entry.root = root
	if len(plan.steps) == 0 {
		plan.source = nil
	}
	return entry, nil
}

func (t *memoTree) resolveMemo(key string, old *memoEntry, parentID string, slot int) (*memoEntry, error) {
	if plan := t.drafts[key]; plan != nil {
		return t.resolve(plan, nil, parentID, slot)
	}
	return t.resolve(old.plan, old, parentID, slot)
}

func (t *memoTree) materialize(entry *memoEntry, source *widgets.Node, cursor *int) (*widgets.Node, error) {
	if source.Type == memoMarker {
		(*cursor)++
		child := t.entries[source.ID]
		if len(child.inline) > 0 {
			entry.inline = append(entry.inline, memoInline{name: source.ID})
		}
		return child.root, nil
	}
	n := *source
	if n.ID == "" {
		n.ID = entry.ids[*cursor].id
		(*cursor)++
	}
	if len(n.InlineActions) != 0 {
		n.Props = maps.Clone(n.Props)
		if err := bindNodeInline(&n, func(name string, fn GoActionFunc) {
			entry.inline = append(entry.inline, memoInline{name, fn})
		}); err != nil {
			return nil, err
		}
	}
	entry.nodes = append(entry.nodes, &n)
	if len(source.Children) != 0 {
		n.Children = make([]*widgets.Node, len(source.Children))
		for i, child := range source.Children {
			mounted, err := t.materialize(entry, child, cursor)
			if err != nil {
				return nil, err
			}
			n.Children[i] = mounted
		}
	}
	if err := widgets.ValidateNode(&n, &entry.textBytes, collections.Validate, primitives.Validate, editors.Validate); err != nil {
		return nil, err
	}
	if n.Type == "custom" && t.previousRuntime != nil {
		inheritCustomCursor(&n, t.previousRuntime.Nodes[n.ID])
	}
	entry.features.merge(featuresOf(&n))
	return &n, nil
}

func (t *memoTree) registerInlineActions(r *Runtime, part *memoEntry) {
	for _, op := range part.inline {
		if op.fn == nil {
			t.registerInlineActions(r, t.entries[op.name])
		} else {
			r.registerInlineAction(op.name, op.fn)
		}
	}
}

func (t *memoTree) validate(r *Runtime, root *memoEntry, previous memoCache) error {
	recheck := previous.actionsRev != r.actionsRev || previous.allowHostActions != r.AllowHostActions ||
		r.actions != nil || !maps.Equal(previous.inlineActionKeys, r.inlineActionKeys)
	var features treeFeatures
	var textBytes int
	add := func(part *memoEntry, checkActions bool) error {
		textBytes += part.textBytes
		if textBytes > core.MaxText {
			return errors.New("tree text exceeds 1 MiB")
		}
		features.merge(part.features)
		for _, node := range part.nodes {
			r.Nodes[node.ID] = node
			if checkActions {
				if err := r.validateNodeActions(node); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := add(root, true); err != nil {
		return err
	}
	for _, key := range t.keys {
		entry := t.entries[key]
		if err := add(entry, recheck || entry != previous.entries[key]); err != nil {
			return err
		}
	}
	if features.anchors {
		if _, err := widgets.AnchorLinks(r.Root); err != nil {
			return err
		}
	}
	r.hasAnchors, r.hasCursorAnchors = features.anchors, features.cursorAnchors
	r.hasVirtualLists = features.virtualLists
	r.hasTabs, r.hasTooltips = features.tabs, features.tooltips
	r.focusLifecycle.hasAuto, r.focusLifecycle.hasEvents = features.autoFocus, features.focusEvents
	return r.validateKeymapActions()
}

func (f *treeFeatures) merge(other treeFeatures) {
	f.anchors = f.anchors || other.anchors
	f.virtualLists = f.virtualLists || other.virtualLists
	f.tabs = f.tabs || other.tabs
	f.tooltips = f.tooltips || other.tooltips
	f.cursorAnchors = f.cursorAnchors || other.cursorAnchors
	f.autoFocus = f.autoFocus || other.autoFocus
	f.focusEvents = f.focusEvents || other.focusEvents
}
