package input

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/VintlGvard/LugoTUI/internal/widgets/primitives"
	"github.com/gdamore/tcell/v2"
)

func EditorWantsArrow(n *widgets.Node, dir string, spatialNav bool) bool {
	if target, disabled := ExplicitNavTarget(n, dir); target != "" || disabled {
		return false
	}
	if n.Type == "input" && (dir == "up" || dir == "down") && (widgets.Flag(n, "spatial_nav") || spatialNav) {
		return false
	}
	return true
}

func HandleEditorControlKey(ctx *widgets.Context, st *State, n *widgets.Node, e *tcell.EventKey, spatialNav bool) (bool, error) {
	if n == nil || widgets.Flag(n, "disabled") || (n.Type != "input" && n.Type != "textarea") {
		return false, nil
	}
	if dir := EventArrowDir(e); dir != "" && !EditorWantsArrow(n, dir, spatialNav) {
		return false, nil
	}
	s := ctx.State[n.ID]
	if s == nil {
		return false, nil
	}
	g := text.Graphemes(s.Value)
	s.Cursor = max(0, min(s.Cursor, len(g)))
	old := s.Cursor
	shift := e.Modifiers()&tcell.ModShift != 0
	clipboard := ensureClipboard(ctx)
	switch e.Key() {
	case tcell.KeyLeft:
		s.Cursor = max(0, s.Cursor-1)
	case tcell.KeyRight:
		s.Cursor = min(len(g), s.Cursor+1)
	case tcell.KeyHome:
		s.Cursor = 0
		if n.Type == "textarea" {
			s.Cursor = old
			for s.Cursor > 0 && g[s.Cursor-1] != "\n" {
				s.Cursor--
			}
		}
	case tcell.KeyEnd:
		s.Cursor = len(g)
		if n.Type == "textarea" {
			s.Cursor = old
			for s.Cursor < len(g) && g[s.Cursor] != "\n" {
				s.Cursor++
			}
		}
	case tcell.KeyUp, tcell.KeyDown:
		step := -1
		if e.Key() == tcell.KeyDown {
			step = 1
		}
		_, positions := editors.Index(n, s, editors.Rect(n, s).W)
		p := positions[old]
		s.Cursor = NearestPosition(positions, p[0], max(0, p[1]+step))
	case tcell.KeyCtrlA:
		s.Anchor = 0
		s.Cursor = len(g)
		return true, nil
	case tcell.KeyCtrlC:
		if widgets.IsSensitiveNode(n) {
			return true, nil
		}
		selected := s.Value
		if s.Anchor >= 0 && s.Anchor != s.Cursor {
			a, b := max(0, min(s.Anchor, s.Cursor)), min(len(g), max(s.Anchor, s.Cursor))
			selected = strings.Join(g[a:b], "")
		}
		return true, clipboard.Write(selected)
	case tcell.KeyCtrlX:
		if widgets.IsSensitiveNode(n) {
			return true, nil
		}
		if s.Anchor >= 0 && s.Anchor != s.Cursor {
			a, b := max(0, min(s.Anchor, s.Cursor)), min(len(g), max(s.Anchor, s.Cursor))
			if err := clipboard.Write(strings.Join(g[a:b], "")); err != nil {
				return true, err
			}
			state.SaveEdit(s)
			state.ReplaceSelection(s, "")
			return true, ctx.Changed(n, s)
		}
		return true, nil
	case tcell.KeyCtrlV:
		if ctx.RequestPaste != nil {
			return true, ctx.RequestPaste(n.ID)
		}
		clipText, err := clipboard.Read()
		if err != nil || clipText == "" {
			return true, err
		}
		return true, Paste(ctx, st, clipText)
	case tcell.KeyCtrlZ:
		if len(s.Undo) > 0 {
			s.Redo = append(s.Redo, s.Value)
			s.Value = s.Undo[len(s.Undo)-1]
			s.Undo = s.Undo[:len(s.Undo)-1]
			s.Cursor = len(text.Graphemes(s.Value))
			s.Anchor = -1
			return true, ctx.Changed(n, s)
		}
		return true, nil
	case tcell.KeyCtrlY:
		if len(s.Redo) > 0 {
			s.Undo = append(s.Undo, s.Value)
			s.Value = s.Redo[len(s.Redo)-1]
			s.Redo = s.Redo[:len(s.Redo)-1]
			s.Cursor = len(text.Graphemes(s.Value))
			s.Anchor = -1
			return true, ctx.Changed(n, s)
		}
		return true, nil
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if s.Anchor < 0 || s.Anchor == s.Cursor {
			if s.Cursor == 0 {
				return true, nil
			}
			s.Anchor = s.Cursor - 1
		}
		state.SaveEdit(s)
		state.ReplaceSelection(s, "")
		return true, ctx.Changed(n, s)
	case tcell.KeyDelete:
		if s.Anchor < 0 || s.Anchor == s.Cursor {
			if s.Cursor == len(g) {
				return true, nil
			}
			s.Anchor = s.Cursor + 1
		}
		state.SaveEdit(s)
		state.ReplaceSelection(s, "")
		return true, ctx.Changed(n, s)
	case tcell.KeyEnter:
		if n.Type == "input" || e.Modifiers()&tcell.ModCtrl != 0 {
			return true, ctx.Dispatch(core.OriginWidget, n.ID, widgets.Str(n, "on_submit", ""), map[string]any{"id": n.ID, "value": s.Value, "error": editors.Validation(n, s.Value)})
		}
		return false, nil
	default:
		return false, nil
	}
	if s.Cursor != old {
		if shift && s.Anchor < 0 {
			s.Anchor = old
		} else if !shift {
			s.Anchor = -1
		}
		return true, nil
	}
	return e.Key() == tcell.KeyLeft || e.Key() == tcell.KeyRight || e.Key() == tcell.KeyHome || e.Key() == tcell.KeyEnd, nil
}

func HandleKey(ctx *widgets.Context, opts Options, e *tcell.EventKey) error {
	ReconcileFocus(ctx, opts.Focus)
	if (e.Key() == tcell.KeyEnter || e.Key() == tcell.KeyCtrlV || e.Key() == tcell.KeyRune && e.Rune() == ' ') && ActivationBlocked(ctx, opts.Focus) {
		return nil
	}
	scope := ScopeFromContext(ctx)
	n := ctx.Nodes[ctx.Focus]
	if ctx.Selection.Active {
		if e.Key() == tcell.KeyEscape {
			ctx.Selection.Clear()
			if opts.Focus != nil {
				opts.Focus.Selecting = false
			}
			return nil
		}
		if e.Key() == tcell.KeyCtrlC && !ctx.Selection.Empty() {
			if selNode := ctx.Nodes[ctx.Selection.NodeID]; selNode != nil {
				return copySelectedNodeText(ctx, selNode)
			}
		}
	}
	chord := opts.Chord
	if chord == nil && opts.Focus != nil {
		chord = opts.Focus.Chord
	}
	if chord != nil {
		chord.Expire(chord.now())
		if chord.Active() {
			ck := scopeKeymapForChord(ctx.Root, scope, opts)
			action, status := ck.MatchChord(chord, e)
			switch status {
			case ChordMatched:
				return ctx.Dispatch(core.OriginKeymap, scope.ID, action, keyEventPayload(scope.ID, ctx.Focus, e))
			case ChordPending, ChordCancelled, ChordMismatch:
				return nil
			}
		}
	}
	if n != nil && !widgets.Flag(n, "disabled") && IsCollectionEditing(ctx, n) {
		if n.RawKey != nil && n.RawKey(e) {
			return nil
		}
		if handled, err := collections.HandleKey(ctx, n, e); handled || err != nil {
			return err
		}
	}
	if e.Key() == tcell.KeyEscape && widgets.ResolveOverlayIndex(ctx).ActiveModal() != nil {
		closeOnEsc := true
		if v, ok := scope.Props["close_on_esc"].(bool); ok {
			closeOnEsc = v
		}
		if closeOnEsc && opts.CloseModal != nil {
			return opts.CloseModal(scope.ID)
		}
	}
	if n != nil {
		if n.RawKey != nil && n.RawKey(e) {
			return nil
		}
		if km, ok := n.Props["keymap"].(map[string]any); ok {
			if act := MatchKeymapAny(km, e); act != "" {
				return ctx.Dispatch(core.OriginKeymap, n.ID, act, keyEventPayload(n.ID, ctx.Focus, e))
			}
		}
		if onKey := widgets.Str(n, "on_key", ""); onKey != "" {
			return ctx.Dispatch(core.OriginWidget, n.ID, onKey, keyEventPayload(n.ID, ctx.Focus, e))
		}
		if !widgets.Flag(n, "disabled") {
			if IsCollectionEditing(ctx, n) {
				if handled, err := collections.HandleKey(ctx, n, e); handled || err != nil {
					return err
				}
			}
			if e.Key() == tcell.KeyCtrlV && n.Type != "input" && n.Type != "textarea" && n.PasteFn != nil {
				if ctx.RequestPaste != nil {
					return ctx.RequestPaste(n.ID)
				}
				clip := ensureClipboard(ctx)
				clipText, err := clip.Read()
				if err != nil || clipText == "" {
					return err
				}
				return Paste(ctx, opts.Focus, clipText)
			}
			if n.Type == "input" || n.Type == "textarea" {
				if handled, err := editors.HandleKey(ctx, n, e); handled || err != nil {
					return err
				}
				if handled, err := HandleEditorControlKey(ctx, opts.Focus, n, e, opts.SpatialNav); handled || err != nil {
					return err
				}
			}
		}
	}
	if chord != nil {
		needChord := opts.CompiledKeymap.HasChords() || chord.Active()
		if !needChord && scope != nil {
			if km, ok := scope.Props["keymap"].(map[string]any); ok && mapHasChords(km) {
				needChord = true
			}
		}
		if needChord {
			ck := scopeKeymapForChord(ctx.Root, scope, opts)
			action, status := ck.MatchChord(chord, e)
			if status == ChordMatched {
				return ctx.Dispatch(core.OriginKeymap, scope.ID, action, keyEventPayload(scope.ID, ctx.Focus, e))
			}
			if status == ChordPending || status == ChordCancelled || status == ChordMismatch {
				return nil
			}
		}
	}
	if action := scopeKeymapAction(ctx.Root, scope, opts.Keymap, opts.CompiledKeymap, e); action != "" {
		return ctx.Dispatch(core.OriginKeymap, scope.ID, action, map[string]any{"key": e.Name(), "focus": ctx.Focus})
	}
	if handled, err := primitives.HandleBindingKey(ctx, scope, e); handled || err != nil {
		return err
	}
	if e.Key() == tcell.KeyTab || e.Key() == tcell.KeyBacktab {
		FocusStep(ctx, opts.Focus, e.Key() == tcell.KeyBacktab)
		return nil
	}
	if n == nil {
		return BubbleAncestorKey(ctx, scope, nil, e)
	}
	dir := EventArrowDir(e)
	if dir != "" {
		if target, disabled := ExplicitNavTarget(n, dir); target != "" || disabled {
			if disabled {
				return nil
			}
			if FocusDirection(ctx, opts.Focus, dir) {
				return nil
			}
		}
		if n.Type == "button" {
			FocusDirection(ctx, opts.Focus, dir)
			return nil
		}
		if n.Type == "input" && (dir == "up" || dir == "down") {
			if widgets.Flag(n, "spatial_nav") || opts.SpatialNav {
				if FocusDirection(ctx, opts.Focus, dir) {
					return nil
				}
			}
		}
		if (n.Type == "table" || n.Type == "list" || n.Type == "scroll" || n.Type == "viewport" || n.Type == "tree") && (dir == "left" || dir == "right") {
			if widgets.Flag(n, "spatial_nav") || opts.SpatialNav {
				if FocusDirection(ctx, opts.Focus, dir) {
					return nil
				}
			}
		}
	}
	s := ctx.State[n.ID]
	if handled, err := collections.HandleKey(ctx, n, e); handled || err != nil {
		return err
	}
	if handled, err := primitives.HandleKey(ctx, n, e); handled || err != nil {
		return err
	}
	if def, ok := widgets.DefaultRegistry().Lookup(n.Type); ok && def.Handle != nil {
		if handled, err := def.Handle(ctx, n, e); handled || err != nil {
			return err
		}
	}
	if n.Type == "list" {
		items := ctx.Items(n)
		s.Selected = max(0, min(s.Selected, len(items)-1))
		switch e.Key() {
		case tcell.KeyHome:
			s.Selected = 0
		case tcell.KeyEnd:
			s.Selected = max(0, len(items)-1)
		case tcell.KeyPgUp:
			s.Selected = max(0, s.Selected-max(1, layout.ContentRect(n).H))
		case tcell.KeyPgDn:
			s.Selected = min(max(0, len(items)-1), s.Selected+max(1, layout.ContentRect(n).H))
		case tcell.KeyUp:
			s.Selected = max(0, s.Selected-1)
		case tcell.KeyDown:
			s.Selected = min(max(0, len(items)-1), s.Selected+1)
		case tcell.KeyEnter:
			if len(items) == 0 {
				return nil
			}
			value := items[s.Selected]
			return ctx.Dispatch(core.OriginWidget, n.ID, widgets.Str(n, "on_select", ""), collections.EventPayload(n, s.Selected+1, value))
		}
		return nil
	}
	if n.Type == "scroll" {
		maxScroll := max(0, n.Cache.ScrollExtent-layout.ContentRect(n).H)
		switch e.Key() {
		case tcell.KeyUp:
			s.Scroll = max(0, s.Scroll-1)
		case tcell.KeyDown:
			s.Scroll++
			if n.Cache.ScrollExtent > 0 {
				s.Scroll = min(s.Scroll, maxScroll)
			}
		case tcell.KeyPgUp:
			s.Scroll = max(0, s.Scroll-max(1, layout.ContentRect(n).H))
		case tcell.KeyPgDn:
			s.Scroll += max(1, layout.ContentRect(n).H)
			if n.Cache.ScrollExtent > 0 {
				s.Scroll = min(s.Scroll, maxScroll)
			}
		case tcell.KeyHome:
			s.Scroll = 0
		case tcell.KeyEnd:
			if n.Cache.ScrollExtent > 0 {
				s.Scroll = maxScroll
			}
		}
		return nil
	}
	return BubbleAncestorKey(ctx, scope, n, e)
}

func Paste(ctx *widgets.Context, st *State, raw string) error {
	ReconcileFocus(ctx, st)
	if ActivationBlocked(ctx, st) {
		return nil
	}
	n := ctx.Nodes[ctx.Focus]
	if n != nil && !widgets.Flag(n, "disabled") && n.PasteFn != nil && n.PasteFn(raw) {
		return nil
	}
	if n == nil || (n.Type != "input" && n.Type != "textarea") {
		return nil
	}
	var clean strings.Builder
	clean.Grow(len(raw))
	if n.Type == "input" {
		for _, c := range raw {
			if c == '\n' || c == '\r' || c == '\t' {
				clean.WriteByte(' ')
			} else if c >= 32 && c != 0x7f {
				clean.WriteRune(c)
			}
		}
	} else {
		normalized := strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), "\r", "\n")
		for _, c := range normalized {
			if c == '\t' {
				clean.WriteByte(' ')
			} else if c == '\n' || (c >= 32 && c != 0x7f) {
				clean.WriteRune(c)
			}
		}
	}
	s := ctx.State[n.ID]
	changed, err := editors.Insert(n, s, clean.String())
	if err != nil || !changed {
		return err
	}
	return ctx.Changed(n, s)
}
