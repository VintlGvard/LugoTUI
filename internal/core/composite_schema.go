package core

type CompositeSchema struct {
	Go, Lua, Root, Fields string
}

func CompositeSchemas() []CompositeSchema {
	return []CompositeSchema{
		{Go: "Dialog", Lua: "dialog", Root: "panel", Fields: "id, title, body (widget), actions (widget array), panel properties"},
		{Go: "ConfirmDialog", Lua: "confirm_dialog", Root: "panel", Fields: "id, title, text, on_confirm, on_cancel, panel properties"},
		{Go: "CommandPalette", Lua: "command_palette", Root: "panel", Fields: "id, title, keys (Help/KeyBinding metadata; defaults to registered bindings), panel properties"},
	}
}
