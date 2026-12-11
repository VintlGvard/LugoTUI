package widgets

import "github.com/VintlGvard/LugoTUI/internal/core"

func DialogProps() map[string]any {
	return map[string]any{
		"modal": true, "border": true, "portal": true,
		"layer": string(core.LayerDialog), "backdrop": "dim", "close_on_esc": true,
		"padding": 1, "gap": 1, "width": "90%", "max_width": 64, "max_height": "100%",
	}
}

func Dialog(id, title string, body *Node, actions ...*Node) *Node {
	n := Modal(id, title).PropsMap(DialogProps())
	if body != nil {
		n.Add(body)
	}
	if len(actions) != 0 {
		n.Add(Row(actions...).Justify("end").Gap(1))
	}
	return n
}

func ConfirmDialog(id, title, message, confirm, cancel string) *Node {
	return Dialog(id, title, Text(message),
		Button("Cancel").SetID(id+"/cancel").AutoFocus().DialogCancel(),
		Button("Confirm", confirm).SetID(id+"/confirm").Disabled(confirm == ""),
	).OnClose(cancel).GuardActivation(true)
}

func (n *Node) DialogCancel() *Node { return n.Prop("dialog_cancel", true) }
