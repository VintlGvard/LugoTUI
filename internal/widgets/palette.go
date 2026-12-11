package widgets

import "github.com/VintlGvard/LugoTUI/internal/core"

const PaletteEmptyText = "No matching commands"

func CommandPalette(id string, bindings ...core.KeyBinding) *Node {
	list := List().SetID(id+"/commands").AlwaysFilter(true).AutoFocus().Height(12).
		Prop("command_palette", true).Prop("show_help", false).Prop("show_status", false).
		EmptyText(PaletteEmptyText)
	if len(bindings) != 0 {
		list.Prop("keys", keyBindingProps(bindings))
	}
	return Dialog(id, "Command palette", list).GuardActivation(true)
}

func IsPaletteList(n *Node) bool { return n.Type == "list" && Flag(n, "command_palette") }
