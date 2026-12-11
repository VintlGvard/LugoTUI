package runtime

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/input"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func (r *Runtime) syncTextSelection(ctx *widgets.Context) {
	r.selection, r.selectionSource = ctx.Selection, ctx.SelectionSource
}

func (r *Runtime) clearTextSelection() {
	r.selection.Clear()
	r.selectionSource = widgets.TextSelectionSource{}
	if r.selecting {
		r.selecting = false
		r.dragID = ""
	}
}

func (r *Runtime) reconcileTextSelection() {
	if r.selection.Active {
		ctx := r.visualContext()
		st := input.State{Selecting: r.selecting, DragID: r.dragID}
		input.ReconcileTextSelection(&ctx, &st)
		r.syncTextSelection(&ctx)
		r.selecting, r.dragID = st.Selecting, st.DragID
	}
}

func (r *Runtime) refreshInputLayout() {
	if r.layoutSizeKnown && !r.inAction && (!r.layoutValid || r.lastLayoutRev != r.Revision) &&
		(r.selection.Active || widgets.IsFormattedViewport(r.Nodes[r.Focus])) {
		r.placeLayout(r.layoutViewport())
	}
}

func (r *Runtime) Selection() core.SelectionState {
	if r == nil {
		return core.SelectionState{}
	}
	return r.selection
}

func (r *Runtime) ClearSelection() {
	if r != nil && !r.inRender {
		r.clearTextSelection()
	}
}
