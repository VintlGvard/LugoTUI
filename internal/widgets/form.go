package widgets

import (
	"errors"
	"iter"

	"github.com/VintlGvard/LugoTUI/internal/state"
)

func Form(children ...*Node) *Node    { return NewNode("form", children...) }
func FormSubmit(label string) *Node   { return Button(label).Prop("form_action", "submit") }
func FormCancel(label string) *Node   { return Button(label).Prop("form_action", "cancel") }
func FieldError(fieldID string) *Node { return Text("").Prop("field_error", fieldID) }
func FormSummary() *Node              { return Text("").Prop("form_summary", true) }

func (n *Node) Required(required bool) *Node { return n.Prop("required", required) }
func (n *Node) OnCancel(action string) *Node { return n.Prop("on_cancel", action) }
func (n *Node) OnCancelFunc(fn any) *Node    { return n.SetInlineAction("on_cancel", fn) }

func IsFormField(n *Node) bool {
	switch n.Type {
	case "input", "textarea", "checkbox", "switch", "radio_group", "select":
		return Str(n, "bind", "") != ""
	default:
		return false
	}
}

func IsFormValuePresent(n *Node, value any) bool {
	switch n.Type {
	case "radio_group", "select":
		return choiceOptions(n).index(value) >= 0
	case "checkbox", "switch":
		checked, _ := value.(bool)
		return checked
	default:
		return false
	}
}

func ValidateFormProps(n *Node) error {
	if n.Props["form_action"] != nil && n.Type != "button" {
		return errors.New("form_action requires a button")
	}
	if n.Props["field_error"] != nil || n.Props["form_summary"] != nil {
		if n.Type != "text" || n.Props["field_error"] != nil && Flag(n, "form_summary") {
			return errors.New("field_error or form_summary requires a text node")
		}
	}
	if Flag(n, "required") && !IsFormField(n) {
		return errors.New("required needs a bound form field")
	}
	if n.Props["on_cancel"] != nil && n.Type != "form" {
		return errors.New("on_cancel requires a form")
	}
	return nil
}

func FormFields(form *Node, data map[string]any, states map[string]*state.WidgetState) iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		var visit func(*Node) bool
		visit = func(n *Node) bool {
			if n == nil || n.Type == "form" || n.Cache.AnchorUnresolved || Flag(n, "hidden") || Flag(n, "disabled") {
				return true
			}
			if IsFormField(n) {
				return yield(n)
			}
			if n.Type == "tabs" {
				active := TabIndex(n, ResolveControlValue(n, "active", data, states[n.ID]))
				return active < 0 || visit(n.Children[active])
			}
			for _, child := range n.Children {
				if !visit(child) {
					return false
				}
			}
			return true
		}
		for _, child := range form.Children {
			if !visit(child) {
				return
			}
		}
	}
}

func FormInput(n *Node, data map[string]any) state.FormInput {
	key := Str(n, "bind", "")
	return state.FormInput{
		ID: n.ID, Bind: key, Kind: n.Type, Value: state.FormScalar(data[key]), Masked: IsSensitiveNode(n),
		Required: Flag(n, "required"), Rule: Str(n, "validation_pattern", ""), Message: Str(n, "validation_error", ""),
	}
}

func FormReport(n *Node, data map[string]any, states map[string]*state.WidgetState) *state.FormReport {
	s := states[n.ID]
	if s == nil || s.Primitive == nil || s.Primitive.Form == nil || s.Primitive.Form.Report == nil || Hidden(n) || Flag(n, "disabled") {
		return nil
	}
	report := s.Primitive.Form.Report
	i := 0
	for field := range FormFields(n, data, states) {
		if i >= len(report.Inputs) || report.Inputs[i] != FormInput(field, data) {
			return nil
		}
		i++
	}
	if i != len(report.Inputs) {
		return nil
	}
	return report
}
