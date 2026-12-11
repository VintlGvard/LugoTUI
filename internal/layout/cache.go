package layout

import (
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func InvalidateMeasure(n *widgets.Node) {
	n.Cache.ResetMeasurement()
	for _, c := range n.Children {
		InvalidateMeasure(c)
	}
}

func SyncLayoutText(root *widgets.Node, data map[string]any, states map[string]*state.WidgetState) bool {
	textChanged := false
	var bindText func(*widgets.Node, bool, *state.FormReport)
	bindText = func(n *widgets.Node, inactivePane bool, form *state.FormReport) {
		if n == nil {
			return
		}
		var bound string
		var isBound bool
		inactive := inactivePane || n.Type == "toast" && widgets.ToastDismissed(n, states[n.ID])
		if n.Cache.LayoutInactive != inactive {
			n.Cache.LayoutInactive = inactive
			textChanged = true
		}
		if n.Type == "form" {
			form = widgets.FormReport(n, data, states)
		}
		formDisplay := false
		if form != nil && n.Type == "text" {
			if id := widgets.Str(n, "field_error", ""); id != "" {
				bound, formDisplay = form.Errors[id], true
			} else if widgets.Flag(n, "form_summary") {
				bound, formDisplay = form.Summary, true
			}
		}
		n.Cache.FormDisplay = formDisplay
		if formDisplay {
			isBound = true
		} else if n.Type == "text" || n.Type == "button" || n.Type == "viewport" {
			if _, rich := widgets.RichViewportDocument(n); !rich {
				key := widgets.Str(n, "bind", "")
				if key != "" {
					bound, isBound = data[key].(string)
				}
			}
		} else if autoHeightEditor(n) {
			if editor := states[n.ID]; editor != nil {
				bound, isBound = editor.Value, true
			}
		}
		curText := widgets.Str(n, "text", "")
		if n.Cache.LayoutText != bound || n.Cache.LayoutBound != isBound || n.Cache.LastPropText != curText {
			n.Cache.LayoutText, n.Cache.LayoutBound, n.Cache.LastPropText = bound, isBound, curText
			textChanged = true
		}
		if n.Type == "tabs" {
			active := widgets.TabIndex(n, widgets.ResolveControlValue(n, "active", data, states[n.ID]))
			for i, child := range n.Children {
				bindText(child, i != active, form)
			}
			return
		}
		for _, child := range n.Children {
			bindText(child, false, form)
		}
	}
	bindText(root, false, nil)
	return textChanged
}

func ScrollDigest(root *widgets.Node, states map[string]*state.WidgetState) uint64 {
	var h uint64 = 14695981039346656037
	for n := range widgets.Ordered(root) {
		if n.Type == "scroll" {
			if st := states[n.ID]; st != nil {
				for i := 0; i < len(n.ID); i++ {
					h ^= uint64(n.ID[i])
					h *= 1099511628211
				}
				h ^= uint64(st.Scroll) + 0x9e3779b97f4a7c15
				h *= 1099511628211
				h ^= uint64(st.ScrollX)
				h *= 1099511628211
			}
		}
	}
	return h
}
