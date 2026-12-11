package lua

import (
	"fmt"
	"slices"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	glua "github.com/yuin/gopher-lua"
)

type Host struct {
	ViewportSize        func() (int, int)
	PendingChord        func() string
	ReadOnly            func() bool
	Styles              func() map[string]core.Style
	StagedCount         func() int
	StagePatch          func(id string, props map[string]any, source core.SourceLocation) error
	StageReplace        func(id string, tree *widgets.Node, source core.SourceLocation) error
	SetFocus            func(id string)
	Focused             func() string
	FocusDirection      func(dir string) string
	FocusNext           func() string
	FocusPrev           func() string
	ScrollTo            func(id string, offset ...int) error
	ScrollToBottom      func(id string) error
	ScrollToIndex       func(id string, index int) error
	IsAtBottom          func(id string) (bool, error)
	EditorSpans         func(id string) []core.EditorSpan
	BeginFormValidation func(id string) (string, error)
	ApplyFormValidation func(id, ticket string, messages map[string]string) (bool, error)
	Dispatch            func(action string, payload any, replace bool) error
	GetData             func(key string) any
	SetData             func(key string, val any)
	ClipboardGet        func() (string, error)
	ClipboardSet        func(text string) error
	EnterAltScreen      func()
	ExitAltScreen       func()
}

var widgetConstructors = slices.DeleteFunc(core.KnownComponentTypes(), func(kind string) bool { return kind == "custom" })

func WidgetConstructors() []string {
	return slices.Clone(widgetConstructors)
}

var arrayPropKeys = []string{
	"options", "values", "labels",
	"items", "spans", "editor_spans", "columns", "rows", "frames", "keys",
	"highlights", "highlight_lines", "suggestions", "allowed_extensions", "grid_columns", "grid_rows",
}

func registerBindings(L *glua.LState, host Host, render *renderBridge) {
	if strTbl, ok := L.GetGlobal("string").(*glua.LTable); ok {
		L.SetField(strTbl, "rep", L.NewFunction(func(L *glua.LState) int {
			s := L.CheckString(1)
			n := L.CheckInt(2)
			sep := L.OptString(3, "")
			if n <= 0 {
				L.Push(glua.LString(""))
				return 1
			}
			total := int64(len(s))*int64(n) + int64(len(sep))*int64(n-1)
			if int64(len(s)) > core.MaxText || int64(n) > core.MaxText || total > core.MaxText || total < 0 {
				L.RaiseError("string.rep exceeds 1 MiB")
			}
			if sep == "" {
				L.Push(glua.LString(strings.Repeat(s, n)))
				return 1
			}
			var b strings.Builder
			b.Grow(int(total))
			for i := 0; i < n; i++ {
				if i > 0 {
					b.WriteString(sep)
				}
				b.WriteString(s)
			}
			L.Push(glua.LString(b.String()))
			return 1
		}))
	}
	ui := L.NewTable()
	checkWritable := func(L *glua.LState) {
		if host.ReadOnly != nil && host.ReadOnly() {
			L.RaiseError("host mutation is unavailable during render")
		}
	}
	for _, kind := range widgetConstructors {
		kind := kind
		if kind == core.SlotType {
			L.SetField(ui, kind, L.NewFunction(luaSlot))
			continue
		}
		L.SetField(ui, kind, L.NewFunction(func(L *glua.LState) int {
			t := L.CheckTable(1)
			if kind == "toast_host" {
				for key, value := range widgets.ToastHostProps() {
					if t.RawGetString(key) == glua.LNil {
						prop, err := ToLua(L, value, key)
						if err != nil {
							L.RaiseError("toast_host: %s", err)
						}
						t.RawSetString(key, prop)
					}
				}
			}
			t.RawSetString("type", glua.LString(kind))
			L.Push(t)
			return 1
		}))
	}
	L.SetField(ui, "textinput", L.GetField(ui, "input"))
	L.SetField(ui, "dialog", L.NewFunction(func(L *glua.LState) int { return luaDialog(L, false) }))
	L.SetField(ui, "confirm_dialog", L.NewFunction(func(L *glua.LState) int { return luaDialog(L, true) }))
	L.SetField(ui, "command_palette", L.NewFunction(luaCommandPalette))
	L.SetField(ui, "memo", L.NewFunction(render.luaMemo))
	L.SetField(ui, "styled_document", L.NewFunction(luaStyledDocument))
	L.SetField(ui, "plain_text", L.NewFunction(luaPlainText))
	L.SetField(ui, "parse_ansi", L.NewFunction(luaParseANSI))
	L.SetField(ui, "parse_markdown", L.NewFunction(luaParseMarkdown))
	registerMarkdownStream(L, ui)
	L.SetField(ui, "code_block", L.NewFunction(luaCodeBlock))
	L.SetField(ui, "diff_view", L.NewFunction(luaDiffView))
	viewportSize := func() (int, int) {
		if host.ViewportSize == nil {
			return 0, 0
		}
		return host.ViewportSize()
	}
	L.SetField(ui, "viewport_size", L.NewFunction(func(L *glua.LState) int {
		w, h := viewportSize()
		L.Push(glua.LNumber(w))
		L.Push(glua.LNumber(h))
		return 2
	}))
	L.SetField(ui, "breakpoint", L.NewFunction(func(L *glua.LState) int {
		w, _ := viewportSize()
		L.Push(glua.LString(core.ViewportBreakpoint(w)))
		return 1
	}))
	L.SetField(ui, "pending_chord", L.NewFunction(func(L *glua.LState) int {
		prefix := ""
		if host.PendingChord != nil {
			prefix = host.PendingChord()
		}
		L.Push(glua.LString(prefix))
		return 1
	}))
	L.SetField(ui, "key", L.NewFunction(func(L *glua.LState) int {
		L.Push(L.CheckTable(1))
		return 1
	}))
	L.SetField(ui, "scoped_id", L.NewFunction(func(L *glua.LState) int {
		scope, key := L.CheckString(1), L.CheckString(2)
		if len(scope) > core.MaxIDBytes || len(key) > core.MaxIDBytes {
			L.RaiseError("scoped ID exceeds 128 bytes")
		}
		id := core.ScopedID(scope, key)
		if id == "" || len(id) > core.MaxIDBytes {
			L.RaiseError("scoped ID must be non-empty and at most 128 bytes")
		}
		L.Push(glua.LString(id))
		return 1
	}))
	stagePatch := func(id string, tbl *glua.LTable, source core.SourceLocation) {
		count := 0
		if host.StagedCount != nil {
			count = host.StagedCount()
		}
		v, err := plainValue(tbl, 0, &Budget{}, core.MaxNodes, true)
		if err != nil {
			L.RaiseError("operations[%d] patch %q: %s", count+1, id, err)
		}
		props, ok := v.(map[string]any)
		if !ok {
			L.RaiseError("operations[%d] patch %q: properties must be object", count+1, id)
		}
		for _, key := range arrayPropKeys {
			if m, ok := props[key].(map[string]any); ok && len(m) == 0 {
				props[key] = []any{}
			}
		}
		if host.StagePatch != nil {
			if err := host.StagePatch(id, props, source); err != nil {
				L.RaiseError("%s", err)
			}
		}
	}
	patchFn := L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		source := luaCallsite(L)
		if L.GetTop() == 1 {
			tbl := L.CheckTable(1)
			var iterErr error
			tbl.ForEach(func(k, v glua.LValue) {
				if iterErr != nil {
					return
				}
				propsTbl, ok := v.(*glua.LTable)
				if !ok {
					count := 0
					if host.StagedCount != nil {
						count = host.StagedCount()
					}
					iterErr = fmt.Errorf("operations[%d] batch patch %q: properties must be object", count+1, k.String())
					return
				}
				stagePatch(k.String(), propsTbl, source)
			})
			if iterErr != nil {
				L.RaiseError("%s", iterErr)
			}
			return 0
		}
		id := L.CheckString(1)
		stagePatch(id, L.CheckTable(2), source)
		return 0
	})
	L.SetField(ui, "patch", patchFn)
	L.SetField(ui, "patch_all", patchFn)
	L.SetField(ui, "editor_spans", L.NewFunction(func(L *glua.LState) int {
		id := L.CheckString(1)
		var spans []core.EditorSpan
		if host.EditorSpans != nil {
			spans = host.EditorSpans(id)
		}
		L.Push(editorSpansToLua(L, spans))
		return 1
	}))
	registerFormBindings(L, ui, host, checkWritable)
	L.SetField(ui, "scroll_to", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		id := checkScrollID(L)
		if host.ScrollTo == nil {
			return 0
		}
		var err error
		switch L.GetTop() {
		case 2:
			err = host.ScrollTo(id, checkScrollOffset(L, 2))
		case 3:
			err = host.ScrollTo(id, checkScrollOffset(L, 2), checkScrollOffset(L, 3))
		default:
			L.RaiseError("scroll_to expects id, y or id, x, y")
		}
		if err != nil {
			L.RaiseError("%s", err)
		}
		return 0
	}))
	L.SetField(ui, "scroll_to_bottom", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		id := checkScrollID(L)
		if host.ScrollToBottom != nil {
			if err := host.ScrollToBottom(id); err != nil {
				L.RaiseError("%s", err)
			}
		}
		return 0
	}))
	L.SetField(ui, "scroll_to_index", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		id, index := checkScrollID(L), checkScrollOffset(L, 2)
		if index < 1 || index > core.MaxVirtualItems {
			L.RaiseError("virtual list index out of range")
		}
		if host.ScrollToIndex != nil {
			if err := host.ScrollToIndex(id, index-1); err != nil {
				L.RaiseError("%s", err)
			}
		}
		return 0
	}))
	L.SetField(ui, "is_at_bottom", L.NewFunction(func(L *glua.LState) int {
		id := checkScrollID(L)
		var bottom bool
		if host.IsAtBottom != nil {
			var err error
			bottom, err = host.IsAtBottom(id)
			if err != nil {
				L.RaiseError("%s", err)
			}
		}
		L.Push(glua.LBool(bottom))
		return 1
	}))
	L.SetField(ui, "replace", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		id := L.CheckString(1)
		count := 0
		if host.StagedCount != nil {
			count = host.StagedCount()
		}
		budget := Budget{ResolveStyles: true}
		if host.Styles != nil {
			budget.Styles = host.Styles()
		}
		tree, err := ParseNodeBudget(L.CheckTable(2), 0, &budget)
		if err != nil {
			L.RaiseError("operations[%d] replace %q: %s", count+1, id, err)
		}
		if host.StageReplace != nil {
			if err := host.StageReplace(id, tree, luaCallsite(L)); err != nil {
				L.RaiseError("%s", err)
			}
		}
		return 0
	}))
	L.SetField(ui, "focus", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		if host.SetFocus != nil {
			host.SetFocus(L.CheckString(1))
		}
		return 0
	}))
	L.SetField(ui, "focused", L.NewFunction(func(L *glua.LState) int {
		focus := ""
		if host.Focused != nil {
			focus = host.Focused()
		}
		if focus == "" {
			L.Push(glua.LNil)
		} else {
			L.Push(glua.LString(focus))
		}
		return 1
	}))
	pushFocusResult := func(id string) int {
		if id == "" {
			L.Push(glua.LNil)
		} else {
			L.Push(glua.LString(id))
		}
		return 1
	}
	L.SetField(ui, "focus_direction", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		dir := strings.ToLower(L.CheckString(1))
		if host.FocusDirection == nil {
			return pushFocusResult("")
		}
		return pushFocusResult(host.FocusDirection(dir))
	}))
	L.SetField(ui, "focus_next", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		if host.FocusNext == nil {
			return pushFocusResult("")
		}
		return pushFocusResult(host.FocusNext())
	}))
	L.SetField(ui, "focus_prev", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		if host.FocusPrev == nil {
			return pushFocusResult("")
		}
		return pushFocusResult(host.FocusPrev())
	}))
	hostTbl := L.NewTable()
	L.SetField(hostTbl, "dispatch", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		action := L.CheckString(1)
		v, err := LuaPlain(L.Get(2), 0)
		if err != nil {
			L.RaiseError("%s", err)
		}
		replace := false
		if L.GetTop() >= 3 {
			if b, ok := L.Get(3).(glua.LBool); ok {
				replace = bool(b)
			} else if tbl, ok := L.Get(3).(*glua.LTable); ok {
				if d := tbl.RawGetString("debounce"); d != glua.LNil && d != glua.LFalse {
					replace = true
				} else if rep := tbl.RawGetString("replace"); rep != glua.LNil && rep != glua.LFalse {
					replace = true
				}
			}
		} else if m, ok := v.(map[string]any); ok {
			if d, ok := m["debounce"]; ok && d != false && d != nil {
				replace = true
			}
		}
		if host.Dispatch != nil {
			if err := host.Dispatch(action, v, replace); err != nil {
				L.RaiseError("%s", err)
			}
		}
		return 0
	}))
	L.SetField(ui, "get", L.NewFunction(func(L *glua.LState) int {
		key := L.CheckString(1)
		var val any
		if host.GetData != nil {
			val = host.GetData(key)
		}
		v, err := ToLua(L, val, "model."+key)
		if err != nil {
			L.RaiseError("%s", err)
		}
		L.Push(v)
		return 1
	}))
	L.SetField(ui, "set", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		key := L.CheckString(1)
		if key == "" {
			L.RaiseError("empty model key")
		}
		v, e := plainValue(L.Get(2), 0, &Budget{}, core.MaxVirtualItems, false)
		if e != nil {
			L.RaiseError("%s", e)
		}
		if host.SetData != nil {
			host.SetData(key, v)
		}
		return 0
	}))
	L.SetField(ui, "clipboard_get", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		var text string
		var err error
		if host.ClipboardGet != nil {
			text, err = host.ClipboardGet()
		}
		if err != nil {
			L.RaiseError("%s", err)
		}
		L.Push(glua.LString(text))
		return 1
	}))
	L.SetField(ui, "clipboard_set", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		text := L.CheckString(1)
		if host.ClipboardSet != nil {
			if err := host.ClipboardSet(text); err != nil {
				L.RaiseError("%s", err)
			}
		}
		return 0
	}))
	L.SetField(ui, "enter_alt_screen", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		if host.EnterAltScreen != nil {
			host.EnterAltScreen()
		}
		return 0
	}))
	L.SetField(ui, "exit_alt_screen", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		if host.ExitAltScreen != nil {
			host.ExitAltScreen()
		}
		return 0
	}))
	L.SetGlobal("ui", ui)
	L.SetGlobal("host", hostTbl)
}

func checkScrollID(L *glua.LState) string {
	id, ok := L.Get(1).(glua.LString)
	if !ok || id == "" || len(id) > core.MaxIDBytes {
		L.ArgError(1, "scroll target ID must be a non-empty string of at most 128 bytes")
	}
	return string(id)
}

func checkScrollOffset(L *glua.LState, arg int) int {
	value, ok := L.Get(arg).(glua.LNumber)
	offset := int(value)
	if !ok || glua.LNumber(offset) != value {
		L.ArgError(arg, "expected an integer")
	}
	return offset
}

func (r *renderBridge) luaMemo(L *glua.LState) int {
	key, ok := L.Get(1).(glua.LString)
	if !ok || len(key) == 0 || len(key) > core.MaxIDBytes {
		L.RaiseError("memo key must be a non-empty string of at most 128 bytes")
	}
	build, ok := L.Get(2).(*glua.LFunction)
	if !ok {
		L.RaiseError("ui.memo %q: builder must be a function", key)
	}
	if r.active != nil {
		return r.active.pushMemo(L, string(key), build)
	}
	if err := L.CallByParam(glua.P{Fn: build, NRet: 1, Protect: true}); err != nil {
		L.RaiseError("ui.memo %q: %s", key, err)
	}
	result, ok := L.Get(-1).(*glua.LTable)
	if !ok {
		L.RaiseError("ui.memo %q: builder must return a node table", key)
	}
	if _, err := ParseNode(result, 0); err != nil {
		L.RaiseError("ui.memo %q: %s", key, err)
	}
	return 1
}
