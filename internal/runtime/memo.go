package runtime

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

const memoMarker = "\x00memo"

type memoCache struct {
	entries          map[string]*memoEntry
	inlineActionKeys map[string]struct{}
	actionsRev       uint64
	allowHostActions bool
}

type memoRender struct {
	drafts          map[string]*memoPlan
	markers         map[*widgets.Node]string
	capturedNodes   int
	capturedMarkers int
	building        int
	err             error
}

func (r *Runtime) Memo(key string, build func() *widgets.Node) *widgets.Node {
	if !r.inRender {
		panic("Memo requires a ViewFunc render")
	}
	if r.memoRender == nil {
		r.memoRender = &memoRender{drafts: make(map[string]*memoPlan), markers: make(map[*widgets.Node]string)}
	}
	m := r.memoRender
	if m.err != nil {
		return nil
	}
	switch {
	case key == "" || len(key) > core.MaxIDBytes:
		m.err = errors.New("memo key must be a non-empty string of at most 128 bytes")
	case build == nil:
		m.err = fmt.Errorf("memo %q requires a builder", key)
	case len(m.drafts) >= core.MaxNodes || m.building > core.MaxDepth:
		m.err = errors.New("memo tree exceeds limits")
	}
	if m.err != nil {
		return nil
	}
	if _, exists := m.drafts[key]; exists {
		m.err = fmt.Errorf("duplicate memo key %q", key)
		return nil
	}
	m.drafts[key] = nil
	if r.memo.entries[key] == nil {
		m.building++
		source := build()
		m.building--
		if m.err != nil {
			return nil
		}
		plan, err := m.capture(source)
		if err != nil {
			m.err = fmt.Errorf("memo %q: %w", key, err)
			return nil
		}
		m.drafts[key] = plan
	}
	marker := &widgets.Node{Type: memoMarker}
	m.markers[marker] = key
	return marker
}

func (m *memoRender) capture(root *widgets.Node) (*memoPlan, error) {
	plan := &memoPlan{}
	var copyNode func(*widgets.Node, memoStep) (*widgets.Node, error)
	copyNode = func(n *widgets.Node, at memoStep) (*widgets.Node, error) {
		if n == nil {
			return nil, errors.New("nil node")
		}
		if at.depth > core.MaxDepth || len(n.Children) > core.MaxNodes {
			return nil, errors.New("tree exceeds limits")
		}
		if key, ok := m.markers[n]; ok {
			m.capturedMarkers++
			if m.capturedMarkers > core.MaxNodes {
				return nil, errors.New("memo tree exceeds limits")
			}
			if n.Type != memoMarker || n.ID != "" || len(n.Props) != 0 || len(n.InlineActions) != 0 || len(n.Children) != 0 ||
				n.CustomPaint != nil || n.RawKey != nil || n.RawMouse != nil || n.PasteFn != nil {
				return nil, fmt.Errorf("memo %q: configure the node inside its builder", key)
			}
			at.node = &widgets.Node{Type: memoMarker, ID: key}
			plan.steps = append(plan.steps, at)
			return at.node, nil
		}
		if n.Type == memoMarker {
			return nil, errors.New("memo node belongs to another render")
		}
		m.capturedNodes++
		if m.capturedNodes > core.MaxNodes {
			return nil, errors.New("tree exceeds limits")
		}
		owned := *n
		owned.Rect, owned.Clip, owned.Cache = core.Rect{}, core.Rect{}, core.Instance{}
		owned.Props = maps.Clone(n.Props)
		owned.InlineActions = maps.Clone(n.InlineActions)
		if err := sanitizeGoNodeProps(&owned); err != nil {
			return nil, err
		}
		plan.count++
		plan.height = max(plan.height, at.depth)
		parentStep := -1
		if owned.ID == "" {
			at.node = &owned
			parentStep = len(plan.steps)
			plan.steps = append(plan.steps, at)
		} else {
			plan.explicitIDs = append(plan.explicitIDs, owned.ID)
		}
		owned.Children = nil
		if len(n.Children) != 0 {
			owned.Children = make([]*widgets.Node, len(n.Children))
			for slot, child := range n.Children {
				next, err := copyNode(child, memoStep{parentID: owned.ID, parentStep: parentStep, slot: slot, depth: at.depth + 1})
				if err != nil {
					return nil, err
				}
				owned.Children[slot] = next
			}
		}
		return &owned, nil
	}
	var err error
	plan.source, err = copyNode(root, memoStep{parentStep: -1})
	return plan, err
}

func (r *Runtime) reconcileMemo(next *widgets.Node, m *memoRender, prev *Runtime) (memoCache, error) {
	if m.err != nil {
		return memoCache{}, m.err
	}
	plan, err := m.capture(next)
	if err != nil {
		return memoCache{}, err
	}
	tree := memoTree{
		drafts: m.drafts, previous: r.memo.entries, previousRuntime: prev,
		entries: make(map[string]*memoEntry, len(m.drafts)), ids: make(map[string]bool, len(r.Nodes)),
	}
	if err := tree.reserveExplicitIDs(plan, 0, 0); err != nil {
		return memoCache{}, err
	}
	root, err := tree.resolve(plan, nil, "", 0)
	if err != nil {
		return memoCache{}, err
	}
	candidate := *r
	candidate.Root = root.root
	candidate.treeIndex = nil
	candidate.Nodes = make(map[string]*widgets.Node, tree.count)
	candidate.GoActions = cloneGoActions(r.GoActions)
	candidate.focusStack = slices.Clone(r.focusStack)
	candidate.chord = r.chord.Clone()
	candidate.resetInlineActions()
	tree.registerInlineActions(&candidate, root)
	if err := tree.validate(&candidate, root, r.memo); err != nil {
		if detail, ok := err.(*core.NodeError); ok {
			report := *detail
			report.NodeRef = nil
			return memoCache{}, &report
		}
		return memoCache{}, err
	}
	var cache memoCache
	if len(tree.entries) != 0 {
		cache = memoCache{
			entries: tree.entries, actionsRev: r.actionsRev,
			inlineActionKeys: maps.Clone(candidate.inlineActionKeys), allowHostActions: candidate.AllowHostActions,
		}
	}
	if err := r.commitReconciled(candidate, prev, true); err != nil {
		return memoCache{}, err
	}
	return cache, nil
}
