package lua

import (
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	glua "github.com/yuin/gopher-lua"
)

func luaCommandPalette(L *glua.LState) int {
	props := L.CheckTable(1)
	id, ok := props.RawGetString("id").(glua.LString)
	if !ok || id == "" {
		L.RaiseError("command_palette: id must be a non-empty string")
	}
	list := luaNode(L, "list")
	list.RawSetString("id", id+"/commands")
	list.RawSetString("keys", props.RawGetString("keys"))
	list.RawSetString("height", glua.LNumber(12))
	list.RawSetString("command_palette", glua.LTrue)
	list.RawSetString("always_filter", glua.LTrue)
	list.RawSetString("auto_focus", glua.LTrue)
	list.RawSetString("show_help", glua.LFalse)
	list.RawSetString("show_status", glua.LFalse)
	list.RawSetString("empty_text", glua.LString(widgets.PaletteEmptyText))
	dialog := L.NewTable()
	dialog.RawSetString("title", glua.LString("Command palette"))
	props.ForEach(func(k, v glua.LValue) {
		switch k.String() {
		case "body", "children", "actions":
			L.RaiseError("command_palette: body and actions are managed")
		case "keys":
		default:
			dialog.RawSetString(k.String(), v)
		}
	})
	dialog.RawSetString("body", list)
	dialog.RawSetString("guard_activation", glua.LTrue)
	L.Push(composeLuaDialog(L, dialog, false))
	return 1
}
