package engine

import (
	"errors"
	"iter"

	"github.com/VintlGvard/LugoTUI/internal/input"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/gdamore/tcell/v2"
)

func sortedChildren(n *Node) []*Node { return widgets.SortedChildren(n) }

func (r *Runtime) inputState() *input.State {
	return &input.State{
		ModalID:       r.modalID,
		PreviousFocus: r.PreviousFocus,
		StagedFocus:   r.stagedFocus,
		DragID:        r.dragID,
		MouseDown:     r.mouseDown,
	}
}

func (r *Runtime) syncInputState(st *input.State) {
	if st == nil {
		return
	}
	r.modalID = st.ModalID
	r.PreviousFocus = st.PreviousFocus
	r.dragID = st.DragID
	r.mouseDown = st.MouseDown
}

func (r *Runtime) nodeVisibleForFocus(n *Node) bool {
	return input.NodeVisibleForFocus(r.Root, n)
}

func (r *Runtime) navRuntime() *Runtime {
	if len(r.Staged) == 0 || r.Root == nil {
		return r
	}
	root := cloneNode(r.Root)
	for _, op := range r.Staged {
		target := findNode(root, op.ID)
		if target == nil {
			continue
		}
		if op.Replace {
			if checkTreeShape(op.Tree) != nil {
				continue
			}
			var replace func(**Node)
			replace = func(p **Node) {
				if (*p).ID == op.ID {
					*p = cloneNode(op.Tree)
					return
				}
				for i := range (*p).Children {
					replace(&(*p).Children[i])
				}
			}
			replace(&root)
		} else {
			for k, v := range op.Props {
				if v == nil {
					delete(target.Props, k)
				} else {
					target.Props[k] = v
				}
			}
		}
	}
	ids := map[string]*Node{}
	var indexNodes func(*Node)
	indexNodes = func(n *Node) {
		if n == nil {
			return
		}
		if n.ID != "" {
			ids[n.ID] = n
		}
		for _, ch := range n.Children {
			indexNodes(ch)
		}
	}
	indexNodes(root)
	if r.Root.Clip.W > 0 || r.Root.Clip.H > 0 {
		Layout(root, r.Root.Rect.W, r.Root.Rect.H)
	}
	return &Runtime{
		Root:          root,
		Nodes:         ids,
		Focus:         r.Focus,
		PreviousFocus: r.PreviousFocus,
		stagedFocus:   r.stagedFocus,
		State:         r.State,
		Data:          r.Data,
	}
}

func (r *Runtime) nextFocusable(back bool) string {
	st := r.inputState()
	ctx := r.widgetContextWithFocus(st)
	id := input.NextFocusable(ctx, st, back)
	r.syncWidgetContext(ctx)
	r.syncInputState(st)
	return id
}

func (r *Runtime) focusStep(back bool) {
	if next := r.nextFocusable(back); next != "" {
		r.Focus = next
	}
}

func explicitNavTarget(n *Node, dir string) (string, bool) {
	return input.ExplicitNavTarget(n, dir)
}

func (r *Runtime) findDirectionNode(curr *Node, dir string) *Node {
	return input.FindDirectionNode(r.Root, curr, dir)
}

func (r *Runtime) focusDirection(dir string) bool {
	st := r.inputState()
	ctx := r.widgetContextWithFocus(st)
	ok := input.FocusDirection(ctx, st, dir)
	r.syncWidgetContext(ctx)
	r.syncInputState(st)
	return ok
}

func visibleNodes(n *Node) iter.Seq[*Node] { return widgets.VisibleNodes(n) }

func (r *Runtime) scope() *Node { return input.Scope(r.Root) }

func (r *Runtime) ReconcileFocus() {
	st := r.inputState()
	ctx := r.widgetContextWithFocus(st)
	input.ReconcileFocus(ctx, st)
	r.syncWidgetContext(ctx)
	r.syncInputState(st)
}

func keyMatches(pattern string, e *tcell.EventKey) bool {
	return terminal.KeyMatches(pattern, e)
}

func (r *Runtime) Key(e *tcell.EventKey) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	r.ClipboardAdapter()
	st := r.inputState()
	ctx := r.widgetContextWithFocus(st)
	opts := input.Options{
		Focus:      st,
		Keymap:     r.keymap,
		SpatialNav: r.spatialNav,
		CloseModal: func(id string) error {
			r.syncWidgetContext(ctx)
			r.syncInputState(st)
			r.Staged = []Operation{{ID: id, Props: map[string]any{"hidden": true}}}
			err := r.Commit()
			r.refreshWidgetContext(ctx)
			*st = *r.inputState()
			return err
		},
	}
	err := input.HandleKey(ctx, opts, e)
	r.syncWidgetContext(ctx)
	r.syncInputState(st)
	return err
}

func (r *Runtime) Mouse(e *tcell.EventMouse) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	st := r.inputState()
	ctx := r.widgetContextWithFocus(st)
	err := input.HandleMouse(ctx, st, e)
	r.syncWidgetContext(ctx)
	r.syncInputState(st)
	return err
}

func (r *Runtime) changed(n *Node, s *WidgetState) error {
	var oldBound any
	var hadBound bool
	boundKey := str(n, "bind", "")
	if boundKey != "" {
		oldBound, hadBound = r.Data[boundKey]
		r.Data[boundKey] = s.Value
	}
	restoreBound := func() {
		if boundKey != "" {
			if hadBound {
				r.Data[boundKey] = oldBound
			} else {
				delete(r.Data, boundKey)
			}
			r.syncBoundWidgets()
		}
	}
	if boundKey != "" {
		if err := ValidateModel(r.Data); err != nil {
			restoreBound()
			return err
		}
	}
	action := str(n, "on_change", "")
	if action == "" {
		if r.inAction {
			r.syncBoundWidgets()
			return nil
		}
		if r.ViewFunc != nil {
			if err := r.reconcileRoot(r.ViewFunc(r)); err != nil {
				restoreBound()
				return err
			}
		} else {
			r.syncBoundWidgets()
			r.Revision++
			r.layoutValid = false
		}
		if boundKey != "" && (!hadBound || !equalDataVal(oldBound, s.Value)) {
			r.notifyState(boundKey, oldBound, s.Value)
		}
		return nil
	}
	err := r.Action(action, map[string]any{"id": n.ID, "value": s.Value, "error": editorValidation(n, s.Value)})
	if err != nil {
		r.Revision++
		return err
	}
	if boundKey != "" && equalDataVal(s.Value, r.Data[boundKey]) && (!hadBound || !equalDataVal(oldBound, s.Value)) {
		r.notifyState(boundKey, oldBound, s.Value)
	}
	return nil
}

func editSave(s *WidgetState) { state.SaveEdit(s) }

func replaceSelection(s *WidgetState, text string) { state.ReplaceSelection(s, text) }

var errInputLimit = editors.ErrInputLimit

func nearestPosition(p [][2]int, x, y int) int { return input.NearestPosition(p, x, y) }

func (r *Runtime) Paste(text string) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	st := r.inputState()
	ctx := r.widgetContextWithFocus(st)
	err := input.Paste(ctx, st, text)
	r.syncWidgetContext(ctx)
	r.syncInputState(st)
	return err
}
