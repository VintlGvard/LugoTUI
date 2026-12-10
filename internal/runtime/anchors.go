package runtime

import (
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func (r *Runtime) needsFocusLayout() bool { return r.hasAnchors || r.hasTabs }

func (r *Runtime) LayoutAnchors(w, h int) bool {
	if !r.needsFocusLayout() || r.inAction || r.inRender {
		return false
	}
	w, h = r.effectiveViewport(w, h)
	firstLayout := !r.layoutSizeKnown
	r.placeLayout(w, h)
	r.ReconcileFocus()
	if firstLayout && r.focusLifecycle.observed.id == "" {
		r.reconcileFocusMounts(nil)
	}
	return true
}

func (r *Runtime) refreshAnchors() {
	if !r.needsFocusLayout() || !r.layoutSizeKnown {
		return
	}
	if !r.layoutValid || r.lastLayoutRev != r.Revision || r.lastScrollDigest != r.scrollDigest() {
		r.LayoutAnchors(r.layoutViewport())
	}
}

func (r *Runtime) finalizeFocus(intent *focusIntent, previousTree *Runtime) (error, error) {
	if !r.needsFocusLayout() || !r.layoutSizeKnown {
		if previousTree != nil {
			r.reconcileFocusMounts(previousTree)
		}
		return r.applyFocusIntent(intent)
	}
	if intent == nil {
		return nil, nil
	}
	return r.reconcilePreviewFocus(previousTree, intent)
}

func (r *Runtime) reconcilePreviewFocus(previousTree *Runtime, intent *focusIntent) (error, error) {
	preview := r.previewLayout()
	preview.ReconcileFocus()
	if previousTree != nil {
		preview.reconcileFocusMounts(previousTree)
	}
	postErr, rollbackErr := preview.applyFocusIntent(intent)
	if rollbackErr == nil {
		r.Focus = preview.Focus
		r.syncInputState(preview.inputState())
		r.focusLifecycle = preview.focusLifecycle
		r.closeLatch, r.chord = preview.closeLatch, preview.chord
		r.selection, r.selectionSource = preview.selection, preview.selectionSource
	}
	return postErr, rollbackErr
}

func (r *Runtime) previewLayout() Runtime {
	preview := *r
	preview.Nodes = make(map[string]*widgets.Node, len(r.Nodes))
	var cloneGeometry func(*widgets.Node) *widgets.Node
	cloneGeometry = func(source *widgets.Node) *widgets.Node {
		node := *source
		node.Cache.ResetLineCache()
		if node.ID != "" {
			preview.Nodes[node.ID] = &node
		}
		if len(source.Children) > 0 {
			node.Children = make([]*widgets.Node, len(source.Children))
			for i, child := range source.Children {
				node.Children[i] = cloneGeometry(child)
			}
		}
		return &node
	}
	if r.Root != nil {
		preview.Root = cloneGeometry(r.Root)
	}
	preview.State = state.CloneStateMap(r.State)
	preview.focusStack = slices.Clone(r.focusStack)
	preview.chord = r.chord.Clone()
	w, h := r.layoutViewport()
	preview.placeLayoutWithCache(w, h, nil)
	return preview
}
