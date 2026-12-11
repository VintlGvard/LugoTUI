package lua

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	glua "github.com/yuin/gopher-lua"
)

func luaDialog(L *glua.LState, confirm bool) int {
	L.Push(composeLuaDialog(L, L.CheckTable(1), confirm))
	return 1
}

func composeLuaDialog(L *glua.LState, props *glua.LTable, confirm bool) *glua.LTable {
	dialog := luaNode(L, "panel")
	for key, value := range widgets.DialogProps() {
		prop, err := ToLua(L, value, key)
		if err != nil {
			L.RaiseError("dialog: %s", err)
		}
		dialog.RawSetString(key, prop)
	}
	props.ForEach(func(key, value glua.LValue) {
		if _, ok := key.(glua.LString); !ok || key.String() == "children" {
			L.RaiseError("dialog: use body and actions for children")
		}
		switch key.String() {
		case "body", "actions":
			if confirm {
				L.RaiseError("confirm_dialog: use text, on_confirm and on_cancel")
			}
		case "on_confirm", "on_cancel":
			if !confirm {
				L.RaiseError("dialog: use actions and on_close")
			}
		case "type":
		default:
			dialog.RawSetString(key.String(), value)
		}
	})
	body, actions := props.RawGetString("body"), props.RawGetString("actions")
	if confirm {
		body, actions = luaConfirmation(L, props)
		dialog.RawSetString("text", glua.LNil)
		dialog.RawSetString("guard_activation", glua.LTrue)
		dialog.RawSetString("on_close", props.RawGetString("on_cancel"))
	}
	if body != glua.LNil {
		if _, ok := body.(*glua.LTable); !ok {
			L.RaiseError("dialog: body must be a widget table")
		}
		dialog.Append(body)
	}
	if actions != glua.LNil {
		list, ok := actions.(*glua.LTable)
		if !ok || list.Len() > core.MaxNodes {
			L.RaiseError("dialog: actions must be a bounded array of widgets")
		}
		row := luaNode(L, "row")
		row.RawSetString("justify", glua.LString("end"))
		row.RawSetString("gap", glua.LNumber(1))
		count := 0
		list.ForEach(func(_, _ glua.LValue) { count++ })
		if count != list.Len() {
			L.RaiseError("dialog: actions must be a dense array")
		}
		for i := 1; i <= count; i++ {
			child, ok := list.RawGetInt(i).(*glua.LTable)
			if !ok {
				L.RaiseError("dialog: action %d must be a widget table", i)
			}
			row.Append(child)
		}
		if count != 0 {
			dialog.Append(row)
		}
	}
	return dialog
}

func luaConfirmation(L *glua.LState, props *glua.LTable) (*glua.LTable, *glua.LTable) {
	id, ok := props.RawGetString("id").(glua.LString)
	if !ok || id == "" {
		L.RaiseError("confirm_dialog: id must be a non-empty string")
	}
	message := luaNode(L, "text")
	message.RawSetString("text", props.RawGetString("text"))
	cancel := luaNode(L, "button")
	cancel.RawSetString("id", id+"/cancel")
	cancel.RawSetString("text", glua.LString("Cancel"))
	cancel.RawSetString("auto_focus", glua.LTrue)
	cancel.RawSetString("dialog_cancel", glua.LTrue)
	accept := luaNode(L, "button")
	accept.RawSetString("id", id+"/confirm")
	accept.RawSetString("text", glua.LString("Confirm"))
	action := props.RawGetString("on_confirm")
	accept.RawSetString("on_click", action)
	if action == glua.LNil || action == glua.LString("") {
		accept.RawSetString("disabled", glua.LTrue)
	}
	buttons := L.NewTable()
	buttons.Append(cancel)
	buttons.Append(accept)
	return message, buttons
}

func luaNode(L *glua.LState, kind string) *glua.LTable {
	node := L.NewTable()
	node.RawSetString("type", glua.LString(kind))
	return node
}
