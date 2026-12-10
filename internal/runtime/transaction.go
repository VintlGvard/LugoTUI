package runtime

import (
	"context"
	"errors"
	"fmt"
	"maps"

	"github.com/VintlGvard/LugoTUI/internal/core"
	scriptlua "github.com/VintlGvard/LugoTUI/internal/script/lua"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
)

func cloneEvents(events []HostEvent) []HostEvent {
	if len(events) == 0 {
		return nil
	}
	out := make([]HostEvent, len(events))
	for i, ev := range events {
		cloned, err := core.CloneValue(ev.Payload)
		if err != nil {
			cloned = ev.Payload
		}
		out[i] = HostEvent{Action: ev.Action, Payload: cloned}
	}
	return out
}

func (r *Runtime) Set(key string, value any) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if key == "" {
		return errors.New("empty model key")
	}
	cloned, err := core.CloneValue(value)
	if err != nil {
		return err
	}
	if r.inAction {
		if cloned == nil {
			delete(r.Data, key)
		} else {
			r.Data[key] = cloned
		}
		return nil
	}
	oldVal, existed := r.Data[key]
	if cloned == nil {
		delete(r.Data, key)
	} else {
		r.Data[key] = cloned
	}
	if err := core.ValidateModel(r.Data); err != nil {
		if existed {
			r.Data[key] = oldVal
		} else {
			delete(r.Data, key)
		}
		return err
	}
	boundSnap := r.snapshotBoundStates()
	r.syncBoundWidgets()
	if r.ViewFunc != nil {
		if err := r.reconcileRoot(r.ViewFunc(r)); err != nil {
			if existed {
				r.Data[key] = oldVal
			} else {
				delete(r.Data, key)
			}
			r.restoreBoundStates(boundSnap)
			return err
		}
	} else {
		r.Revision++
		r.modelRev++
		r.layoutValid = false
	}
	if !existed || !state.EqualValue(oldVal, cloned) {
		r.notifyState(key, oldVal, cloned)
	}
	return nil
}

func (r *Runtime) Update(patch map[string]any) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if len(patch) == 0 {
		return nil
	}
	if r.inAction {
		staged := make(map[string]any, len(patch))
		for k, v := range patch {
			if k == "" {
				return errors.New("empty model key")
			}
			cloned, err := core.CloneValue(v)
			if err != nil {
				return err
			}
			staged[k] = cloned
		}
		for k, cloned := range staged {
			if cloned == nil {
				delete(r.Data, k)
			} else {
				r.Data[k] = cloned
			}
		}
		return nil
	}
	oldData := state.CloneData(r.Data)
	for k, v := range patch {
		if k == "" {
			r.Data = oldData
			return errors.New("empty model key")
		}
		cloned, err := core.CloneValue(v)
		if err != nil {
			r.Data = oldData
			return err
		}
		if cloned == nil {
			delete(r.Data, k)
		} else {
			r.Data[k] = cloned
		}
	}
	if err := core.ValidateModel(r.Data); err != nil {
		r.Data = oldData
		return err
	}
	boundSnap := r.snapshotBoundStates()
	r.syncBoundWidgets()
	if r.ViewFunc != nil {
		if err := r.reconcileRoot(r.ViewFunc(r)); err != nil {
			r.Data = oldData
			r.restoreBoundStates(boundSnap)
			return err
		}
	} else {
		r.Revision++
		r.modelRev++
		r.layoutValid = false
	}
	for k := range patch {
		oldVal := oldData[k]
		newVal := r.Data[k]
		if !state.EqualValue(oldVal, newVal) {
			r.notifyState(k, oldVal, newVal)
		}
	}
	return nil
}

func (r *Runtime) AddInt(key string, delta int) error {
	return r.Set(key, r.Int(key)+delta)
}

func (r *Runtime) ToggleBool(key string) error {
	return r.Set(key, !r.Bool(key))
}

func (r *Runtime) Toggle(key string) bool {
	current := r.Bool(key)
	next := !current
	if err := r.Set(key, next); err != nil {
		return current
	}
	return next
}

func (r *Runtime) Quit() error {
	return ErrQuit
}

func (r *Runtime) Patch(id string, props map[string]any) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.ViewFunc != nil {
		return errors.New("Patch is not supported in reactive ViewFunc mode")
	}
	r.Staged = append(r.Staged, widgets.Operation{ID: id, Props: props})
	if r.inAction {
		return nil
	}
	return r.Commit()
}

func (r *Runtime) Replace(id string, subtree *widgets.Node) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.ViewFunc != nil {
		return errors.New("Replace is not supported in reactive ViewFunc mode")
	}
	r.Staged = append(r.Staged, widgets.Operation{ID: id, Tree: subtree, Replace: true})
	if r.inAction {
		return nil
	}
	return r.Commit()
}

func (r *Runtime) Commit() error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if len(r.Staged) == 0 && r.stagedFocus == nil {
		return nil
	}
	defer func() { r.Staged = nil; r.stagedFocus = nil }()
	root := r.Root
	if len(r.Staged) > 0 {
		root = widgets.CloneNode(r.Root)
	}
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
	for i, op := range r.Staged {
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
	if len(r.Staged) > 0 {
		if e := candidate.bindInlineActions(root); e != nil {
			return operationError(e)
		}
		if e := sanitizeGoTreeProps(root); e != nil {
			return operationError(e)
		}
	}
	ids, e := validateTree(root)
	if e != nil {
		return operationError(e)
	}
	candidate.Root = root
	if e := candidate.validateActions(); e != nil {
		return operationError(e)
	}
	candidate.Nodes = ids
	candidate.State = map[string]*state.WidgetState{}
	candidate.Data = state.CloneData(r.Data)
	candidate.restore(r)
	if e := core.ValidateModel(candidate.Data); e != nil {
		return e
	}
	candidate.ReconcileFocus()
	if r.stagedFocus != nil {
		id := *r.stagedFocus
		n := candidate.Nodes[id]
		if n == nil || !widgets.Focusable(n) {
			return fmt.Errorf("ui.focus: invalid focus: %s (expected visible, enabled focusable node)", id)
		}
		visible := false
		for node := range widgets.VisibleNodes(candidate.Root) {
			if node == n {
				visible = true
				break
			}
		}
		if !visible {
			return fmt.Errorf("ui.focus: invalid focus: %s (hidden ancestor)", id)
		}
		candidate.Focus = id
		if candidate.modalID != "" {
			insideModal := false
			if modal := candidate.Nodes[candidate.modalID]; modal != nil {
				for node := range widgets.Ordered(modal) {
					if node == n {
						insideModal = true
						break
					}
				}
			}
			if !insideModal {
				candidate.PreviousFocus = id
				candidate.ReconcileFocus()
			}
		}
	}
	if len(r.Staged) > 0 {
		candidate.layoutValid = false
		candidate.structureRev++
	}
	candidate.Revision++
	*r = candidate
	return nil
}

func (r *Runtime) SetCommandGuard(guard core.CommandGuard) {
	if r != nil {
		r.CommandGuard = guard
	}
}

func (r *Runtime) copyEffect(eff Effect, depth int, remaining *int) (Effect, error) {
	if depth > 16 {
		return Effect{}, errors.New("effect nesting exceeds 16")
	}
	if eff.Action != "" && !r.hasAction(eff.Action) {
		return Effect{}, fmt.Errorf("unknown action %s", eff.Action)
	}
	if len(eff.Sequence) > *remaining {
		return Effect{}, errors.New("effect sequence exceeds limit")
	}
	*remaining -= len(eff.Sequence)
	if len(eff.Sequence) > 0 {
		steps := make([]Effect, len(eff.Sequence))
		for i, step := range eff.Sequence {
			owned, err := r.copyEffect(step, depth+1, remaining)
			if err != nil {
				return Effect{}, err
			}
			steps[i] = owned
		}
		eff.Sequence = steps
		if eff.Action == "" {
			eff.Action = steps[len(steps)-1].Action
		}
		return eff, nil
	}
	if eff.Work == nil {
		return Effect{}, errors.New("effect work is nil")
	}
	return eff, nil
}

func (r *Runtime) StageEffect(eff Effect) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	remaining := MaxStagedEffects
	owned, err := r.copyEffect(eff, 0, &remaining)
	if err != nil {
		return err
	}
	if owned.Action == "" {
		return errors.New("effect requires a result action")
	}
	if r.inAction {
		if len(r.stagedEffects) >= MaxStagedEffects {
			return errors.New("too many staged effects")
		}
		r.stagedEffects = append(r.stagedEffects, owned)
		return nil
	}
	return r.runEffects([]Effect{owned})
}

func runEffectSequence(ctx context.Context, tc core.TimerClock, steps []Effect) (map[string]any, error) {
	var out map[string]any
	for _, step := range steps {
		if step.Delay > 0 {
			timer := tc.NewTimer(step.Delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C():
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		var err error
		if len(step.Sequence) > 0 {
			out, err = runEffectSequence(ctx, tc, step.Sequence)
		} else {
			out, err = step.Work(ctx)
		}
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *Runtime) runEffects(effects []Effect) error {
	tc := core.ResolveTimerClock(r.clock)
	for _, eff := range effects {
		if r.isClosed() {
			return errors.New("runtime closed")
		}
		work := eff.Work
		if len(eff.Sequence) > 0 {
			steps := eff.Sequence
			work = func(ctx context.Context) (map[string]any, error) {
				return runEffectSequence(ctx, tc, steps)
			}
		}
		var err error
		switch {
		case eff.Delay > 0:
			_, err = r.StartTaskDebounced(eff.Name, eff.Delay, eff.Action, work)
		case eff.Name != "":
			_, err = r.StartTaskNamed(eff.Name, eff.Action, work)
		default:
			_, err = r.StartTask(eff.Action, work)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Runtime) DispatchCommand(cmd core.Command) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inAction {
		return errors.New("nested action is not allowed")
	}
	if cmd.ID == "" {
		return nil
	}
	if cmd.Origin == "" {
		cmd.Origin = core.OriginProgram
	}
	if !r.hasAction(cmd.ID) {
		return fmt.Errorf("unknown action %s", cmd.ID)
	}
	if r.CommandGuard != nil {
		if err := r.CommandGuard(cmd); err != nil {
			return err
		}
	}
	return r.executeAction(cmd.ID, cmd.Payload)
}

func (r *Runtime) Action(name string, event map[string]any) error {
	return r.DispatchCommand(core.Command{
		ID:      name,
		Origin:  core.OriginProgram,
		Focus:   r.Focus,
		Payload: event,
	})
}

func (r *Runtime) executeAction(name string, event map[string]any) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inAction {
		return errors.New("nested action is not allowed")
	}
	if name == "" {
		return nil
	}
	if !r.hasAction(name) {
		return fmt.Errorf("unknown action %s", name)
	}
	oldSnap, err := scriptlua.Snapshot(r.L, r.actions)
	if err != nil {
		return err
	}
	oldRoot := r.Root
	oldNodes := r.Nodes
	oldState := state.CloneStateMap(r.State)
	oldRevision := r.Revision
	oldModelRev := r.modelRev
	oldStructureRev := r.structureRev
	oldAnimationRevision := r.AnimationRevision
	oldLayoutValid := r.layoutValid
	oldAltScreen := r.AltScreen
	oldInline := r.Inline
	oldInlineHeight := r.InlineHeight
	oldTheme := r.Theme
	oldClipboard := r.Clipboard
	oldObservers := r.StateObservers
	oldGuard := r.CommandGuard
	oldGoActions := cloneGoActions(r.GoActions)
	oldInlineKeys := maps.Clone(r.inlineActionKeys)
	oldFocus := r.Focus
	oldPrevious := r.PreviousFocus
	oldModal := r.modalID
	oldDragID := r.dragID
	oldMouseDown := r.mouseDown
	oldData := r.Data
	r.Data = state.CloneData(oldData)
	oldEvents := cloneEvents(r.Events)
	oldEffects := append([]Effect(nil), r.stagedEffects...)
	r.Staged = nil
	r.stagedFocus = nil
	r.stagedEffects = nil
	r.stagedClipboard = nil
	r.inAction = true
	committed := false
	defer func() {
		r.inAction = false
		if !committed {
			r.Root = oldRoot
			r.Nodes = oldNodes
			r.State = oldState
			r.Revision = oldRevision
			r.modelRev = oldModelRev
			r.structureRev = oldStructureRev
			r.AnimationRevision = oldAnimationRevision
			r.layoutValid = oldLayoutValid
			r.AltScreen = oldAltScreen
			r.Inline = oldInline
			r.InlineHeight = oldInlineHeight
			r.Theme = oldTheme
			r.Clipboard = oldClipboard
			r.StateObservers = oldObservers
			r.CommandGuard = oldGuard
			r.GoActions = oldGoActions
			r.inlineActionKeys = oldInlineKeys
			r.Data = oldData
			scriptlua.Restore(r.L, oldSnap)
			r.PreviousFocus = oldPrevious
			r.modalID = oldModal
			r.dragID = oldDragID
			r.mouseDown = oldMouseDown
			r.Staged = nil
			r.stagedFocus = nil
			r.stagedEffects = oldEffects
			r.stagedClipboard = nil
			r.Events = oldEvents
			r.Focus = oldFocus
		}
	}()
	ranAny := false
	if r.hasLuaAction(name) {
		if e := scriptlua.CallAction(r.L, r.actions, name, event); e != nil {
			return e
		}
		ranAny = true
	}
	quitRequested := false
	if !ranAny && r.hasGoAction(name) {
		if e := r.GoActions[name](r, event); e != nil {
			if errors.Is(e, ErrQuit) {
				quitRequested = true
			} else {
				return e
			}
		}
		ranAny = true
	}
	if !ranAny && r.AllowHostActions {
		if err := r.EnqueueEvent(name, event); err != nil {
			return err
		}
	}
	if e := core.ValidateModel(r.Data); e != nil {
		return e
	}
	if e := r.Commit(); e != nil {
		return e
	}
	if r.ViewFunc != nil {
		if e := r.reconcileRoot(r.ViewFunc(r)); e != nil {
			return e
		}
	}
	r.syncBoundWidgets()
	r.Revision = oldRevision + 1
	r.modelRev = oldModelRev + 1
	r.layoutValid = false
	pendingEffects := r.stagedEffects
	r.stagedEffects = nil
	clipboardText := r.stagedClipboard
	r.stagedClipboard = nil
	committed = true
	r.inAction = false
	var effectErr error
	if clipboardText != nil {
		if err := r.ClipboardAdapter().Write(*clipboardText); err != nil {
			effectErr = fmt.Errorf("action committed; clipboard write: %w", err)
		}
	}
	if len(r.StateObservers) > 0 {
		for k, v := range r.Data {
			if oldVal, exists := oldData[k]; !exists || !state.EqualValue(oldVal, v) {
				r.notifyState(k, oldVal, v)
			}
		}
		for k, oldVal := range oldData {
			if _, exists := r.Data[k]; !exists {
				r.notifyState(k, oldVal, nil)
			}
		}
	}
	if !quitRequested && len(pendingEffects) > 0 {
		if err := r.runEffects(pendingEffects); err != nil {
			effectErr = errors.Join(effectErr, fmt.Errorf("action committed; starting effects: %w", err))
		}
	}
	if quitRequested {
		return ErrQuit
	}
	return effectErr
}

func (r *Runtime) changed(n *widgets.Node, s *state.WidgetState) error {
	var oldBound any
	var hadBound bool
	boundKey := widgets.Str(n, "bind", "")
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
		if err := core.ValidateModel(r.Data); err != nil {
			restoreBound()
			return err
		}
	}
	action := widgets.Str(n, "on_change", "")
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
		if boundKey != "" && (!hadBound || !state.EqualValue(oldBound, s.Value)) {
			r.notifyState(boundKey, oldBound, s.Value)
		}
		return nil
	}
	err := r.DispatchCommand(core.Command{
		ID:      action,
		Origin:  core.OriginWidget,
		NodeID:  n.ID,
		Focus:   r.Focus,
		Payload: map[string]any{"id": n.ID, "value": s.Value, "error": editors.Validation(n, s.Value)},
	})
	if err != nil {
		r.Revision++
		return err
	}
	if boundKey != "" && state.EqualValue(s.Value, r.Data[boundKey]) && (!hadBound || !state.EqualValue(oldBound, s.Value)) {
		r.notifyState(boundKey, oldBound, s.Value)
	}
	return nil
}
