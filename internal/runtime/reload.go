package runtime

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/input"
	"github.com/VintlGvard/LugoTUI/internal/protocol"
	scriptlua "github.com/VintlGvard/LugoTUI/internal/script/lua"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func (r *Runtime) reloadGoRuntime(chunkName string) (*Runtime, error) {
	if chunkName == "" {
		chunkName = r.ChunkName
	}
	candidate := &Runtime{
		Nodes:             map[string]*widgets.Node{},
		State:             map[string]*state.WidgetState{},
		Data:              state.CloneData(r.Data),
		Theme:             r.Theme,
		themeRev:          r.themeRev,
		Revision:          r.Revision,
		AnimationRevision: r.AnimationRevision,
		modelRev:          r.modelRev,
		structureRev:      r.structureRev,
		generation:        r.generation + 1,
		keymap:            maps.Clone(r.keymap),
		keyBindings:       r.keyBindings.Clone(),
		clock:             r.clock,
		leaderKey:         r.leaderKey,
		chordTimeout:      r.chordTimeout,
		chord: input.ChordState{
			Clock:   r.clock,
			Leader:  r.leaderKey,
			Timeout: r.chordTimeout,
		},
		spatialNav:       r.spatialNav,
		Events:           cloneEvents(r.Events),
		modalID:          r.modalID,
		PreviousFocus:    r.PreviousFocus,
		focusStack:       slices.Clone(r.focusStack),
		focusEpoch:       r.focusEpoch,
		focusLifecycle:   r.focusLifecycle,
		ChunkName:        chunkName,
		Clipboard:        r.Clipboard,
		StateObservers:   append([]state.Observer(nil), r.StateObservers...),
		Inline:           r.Inline,
		InlineHeight:     r.InlineHeight,
		screenSize:       r.screenSize,
		AltScreen:        r.AltScreen,
		windowUnfocused:  r.windowUnfocused,
		mouseOverride:    cloneBoolPtr(r.mouseOverride),
		title:            r.title,
		copyOnSelect:     r.copyOnSelect,
		GoActions:        cloneGoActions(r.GoActions),
		inlineActionKeys: maps.Clone(r.inlineActionKeys),
		AllowHostActions: r.AllowHostActions,
		ViewFunc:         r.ViewFunc,
		RequestPasteFn:   r.RequestPasteFn,
		RequestExecFn:    r.RequestExecFn,
		RequestSuspendFn: r.RequestSuspendFn,
		CommandGuard:     r.CommandGuard,
	}
	if candidate.ViewFunc != nil {
		if err := candidate.commitView(r); err != nil {
			return nil, err
		}
	} else if err := candidate.reconcileWithPrevious(r.Root, r); err != nil {
		return nil, err
	}
	candidate.recompileKeymap()
	return candidate, nil
}

func (r *Runtime) ReloadWithModules(source, chunkName string, readModule scriptlua.ModuleReader) (*Runtime, error) {
	if r.isClosed() {
		return nil, errors.New("runtime closed")
	}
	if r.inRender {
		return nil, ErrMutationDuringRender
	}
	if chunkName == "" {
		chunkName = r.ChunkName
	}
	if source == "" && (r.ViewFunc != nil || (r.L == nil && r.Root != nil)) {
		return r.reloadGoRuntime(chunkName)
	}
	return loadRuntimeWithModules(source, chunkName, r, readModule)
}

func (r *Runtime) Reload(source string) (*Runtime, error) {
	return r.ReloadWithModules(source, "", nil)
}

func (r *Runtime) ReloadNamed(source, chunkName string) (*Runtime, error) {
	return r.ReloadWithModules(source, chunkName, nil)
}

func (r *Runtime) AgentReply(data []byte) []byte {
	if r.inAction {
		return protocol.ReplyError(errors.New("agent request is not allowed inside an action"))
	}
	request, e := protocol.DecodeRequest(data)
	if request.Method == "inspect_metrics" && r.devTools != nil && r.devTools.ipcDebug {
		return r.inspectMetrics(data)
	}
	if e != nil {
		return protocol.ReplyJSON(nil, e)
	}
	switch request.Method {
	case "snapshot":
		snapshot, e := r.Snapshot()
		return protocol.ReplyJSON(json.RawMessage(snapshot), e)
	case "apply":
		e := r.ApplyJSON(request.Packet)
		return protocol.ReplyJSON(map[string]any{"revision": r.Revision}, e)
	case "message":
		if r.isClosed() {
			return protocol.ReplyJSON(nil, errors.New("runtime closed"))
		}
		e := r.DispatchCommand(core.Command{
			ID:      request.Action,
			Origin:  core.OriginIPC,
			Focus:   r.Focus,
			Payload: request.Payload,
		})
		return protocol.ReplyJSON(map[string]any{"revision": r.Revision}, protocol.Wrap(protocol.CodeValidationError, e))
	case "events":
		events := r.Events
		r.Events = nil
		if events == nil {
			events = []HostEvent{}
		}
		return protocol.ReplyJSON(events, nil)
	default:
		return protocol.ReplyJSON(nil, protocol.Wrap(protocol.CodeUnknownCommand, errors.New("unknown method")))
	}
}

func (r *Runtime) ApplyJSON(data []byte) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return protocol.Wrap(protocol.CodeValidationError, ErrMutationDuringRender)
	}
	if r.inAction {
		return protocol.Wrap(protocol.CodeValidationError, errors.New("apply is not allowed inside an action"))
	}
	if r.isReactive() {
		return protocol.Wrap(protocol.CodeValidationError, errors.New("apply is not supported in reactive ViewFunc mode"))
	}
	packet, err := protocol.DecodeApplyPacket(data)
	if err != nil {
		return err
	}
	if packet.Revision != r.Revision {
		return protocol.Wrap(protocol.CodeRevisionConflict, fmt.Errorf("stale revision: have %d", r.Revision))
	}
	if len(packet.Operations) > 256 {
		return protocol.Wrap(protocol.CodeValidationError, errors.New("too many operations"))
	}
	ops := make([]widgets.Operation, 0, len(packet.Operations))
	for i, p := range packet.Operations {
		switch p.Op {
		case "patch":
			ops = append(ops, widgets.Operation{ID: p.ID, Props: p.Props})
		case "replace":
			var tree protocol.NodeJSON
			if err := protocol.StrictJSON(p.Tree, &tree); err != nil {
				return fmt.Errorf("operations[%d].tree: %w", i+1, err)
			}
			subtree := widgets.NodeFromCore(tree.ToNode())
			for n := range widgets.Ordered(subtree) {
				if n.Type == core.SlotType {
					return protocol.Wrap(protocol.CodeValidationError, fmt.Errorf("operations[%d].tree: slots cannot be declared over IPC", i+1))
				}
			}
			ops = append(ops, widgets.Operation{ID: p.ID, Replace: true, Tree: subtree})
		default:
			return protocol.Wrap(protocol.CodeValidationError, fmt.Errorf("operations[%d]: unknown operation %q", i+1, p.Op))
		}
	}
	r.Staged = ops
	return protocol.Wrap(protocol.CodeValidationError, r.Commit())
}

func (r *Runtime) Snapshot() ([]byte, error) {
	layoutValid := r.layoutValid && r.lastLayoutRev == r.Revision && r.lastScrollDigest == r.scrollDigest()
	items := []protocol.SnapshotItem{}
	var walk func(*widgets.Node, bool)
	walk = func(n *widgets.Node, ancestorHidden bool) {
		if n == nil {
			return
		}
		hidden := ancestorHidden || widgets.Hidden(n)
		vis := !hidden && (!layoutValid || (n.Clip.W > 0 && n.Clip.H > 0))
		i := protocol.SnapshotItem{
			ID:        n.ID,
			Type:      n.Type,
			Bounds:    n.Rect,
			Visible:   vis,
			Enabled:   !widgets.Flag(n, "disabled"),
			Focusable: widgets.Focusable(n),
		}
		for _, c := range n.Children {
			i.Children = append(i.Children, c.ID)
		}
		items = append(items, i)
		for _, c := range n.Children {
			walk(c, hidden)
		}
	}
	walk(r.Root, false)
	return protocol.EncodeSnapshot(r.Revision, layoutValid, r.Focus, items)
}
