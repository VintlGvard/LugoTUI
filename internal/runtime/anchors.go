package runtime

import (
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func (r *Runtime) LayoutAnchors(w, h int) bool {
	if !r.hasAnchors || r.inAction || r.inRender {
		return false
	}
	if r.Inline && r.InlineHeight > 0 {
		h = min(h, r.InlineHeight)
	}
	firstLayout := !r.layoutSizeKnown
	r.placeLayout(w, h)
	r.ReconcileFocus()
	if firstLayout && r.focusLifecycle.observed.id == "" {
		r.reconcileFocusMounts(nil)
	}
	return true
}

func (r *Runtime) refreshAnchors() {
	if !r.hasAnchors || !r.layoutSizeKnown {
		return
	}
	if !r.layoutValid || r.lastLayoutRev != r.Revision || r.lastScrollDigest != r.scrollDigest() {
		r.LayoutAnchors(r.lastLayoutW, r.lastLayoutH)
	}
}

func (r *Runtime) finalizeFocus(intent *focusIntent, previousTree *Runtime) (error, error) {
	if !r.hasAnchors || !r.layoutSizeKnown {
		if previousTree != nil {
			r.reconcileFocusMounts(previousTree)
		}
		return r.applyFocusIntent(intent)
	}
	if intent == nil {
		return nil, nil
	}
	preview := *r
	preview.Root = widgets.CloneNode(r.Root)
	preview.Nodes = make(map[string]*widgets.Node, len(r.Nodes))
	for node := range widgets.Ordered(preview.Root) {
		if node.ID != "" {
			preview.Nodes[node.ID] = node
		}
	}
	preview.State = state.CloneStateMap(r.State)
	preview.focusStack = slices.Clone(r.focusStack)
	preview.chord = r.chord.Clone()
	preview.placeLayout(r.lastLayoutW, r.lastLayoutH)
	preview.ReconcileFocus()
	if previousTree != nil {
		preview.reconcileFocusMounts(previousTree)
	}
	postErr, rollbackErr := preview.applyFocusIntent(intent)
	if rollbackErr == nil {
		r.Focus, r.modalID, r.PreviousFocus = preview.Focus, preview.modalID, preview.PreviousFocus
		r.focusStack, r.focusEpoch = preview.focusStack, preview.focusEpoch
		r.focusLifecycle = preview.focusLifecycle
		r.backdropPress, r.chord, r.selection = preview.backdropPress, preview.chord, preview.selection
	}
	return postErr, rollbackErr
}
