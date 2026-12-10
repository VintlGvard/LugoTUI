package runtime

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/input"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
)

var formValidationSequence atomic.Uint64

func (r *Runtime) formButton(button *widgets.Node, role string) error {
	if button.Type != "button" || !widgets.Focusable(button) || !r.OverlayIndex().InScope(button) {
		return nil
	}
	for _, n := range input.FindAncestors(r.Root, button) {
		if n.Type == "form" {
			if widgets.Hidden(n) || widgets.Flag(n, "disabled") {
				return nil
			}
			return r.runFormAction(n, role)
		}
	}
	return errors.New("form button is outside a form")
}

func (r *Runtime) runFormAction(n *widgets.Node, role string) error {
	var fields []*widgets.Node
	var report *state.FormReport
	action := widgets.Str(n, "on_cancel", "")
	if role == "submit" {
		fields = r.formFields(n)
		action = widgets.Str(n, "on_submit", "")
		if report = r.formReport(fields, r.validateFormField); report != nil {
			action = ""
		}
	}
	cmd := core.Command{ID: action, Origin: core.OriginWidget, NodeID: n.ID, Focus: r.Focus}
	if action != "" {
		cmd.Payload = map[string]any{"id": n.ID}
	}
	err := r.focusEvent(func() error {
		return r.dispatchPreparedCommand(cmd, func() error {
			r.publishFormReport(n.ID, fields, report)
			return nil
		})
	})
	if err != nil {
		for field := range widgets.Ordered(n) {
			if (field.Type == "input" || field.Type == "textarea") && widgets.IsSensitiveNode(field) {
				return maskEditorError(field, err)
			}
		}
	}
	return err
}

func (r *Runtime) formFields(form *widgets.Node) []*widgets.Node {
	return slices.Collect(widgets.FormFields(form, r.Data, r.State))
}

func (r *Runtime) formInputs(fields []*widgets.Node) []state.FormInput {
	inputs := make([]state.FormInput, len(fields))
	for i, field := range fields {
		inputs[i] = widgets.FormInput(field, r.Data)
	}
	return inputs
}

func (r *Runtime) validateFormField(field *widgets.Node) string {
	required := widgets.Flag(field, "required")
	if prop := widgets.ControlProperty(field); prop != "" {
		if required && !widgets.IsFormValuePresent(field, widgets.ResolveControlValue(field, prop, r.Data, r.State[field.ID])) {
			return "Required"
		}
		return ""
	}
	text, ok := r.Data[widgets.Str(field, "bind", "")].(string)
	if !ok && r.State[field.ID] != nil {
		text = r.State[field.ID].Value
	}
	if required && strings.TrimSpace(text) == "" {
		return "Required"
	}
	return editors.Validation(field, text)
}

func (r *Runtime) formReport(fields []*widgets.Node, message func(*widgets.Node) string) *state.FormReport {
	var summary strings.Builder
	var clean map[string]string
	for _, field := range fields {
		msg := message(field)
		if msg == "" {
			continue
		}
		if widgets.IsSensitiveNode(field) {
			msg = "Invalid value"
		}
		if clean == nil {
			clean = make(map[string]string, min(len(fields), 32))
		}
		if summary.Len() != 0 {
			summary.WriteByte('\n')
		}
		summary.WriteString(field.ID)
		summary.WriteString(": ")
		summary.WriteString(msg)
		clean[field.ID] = msg
	}
	if len(clean) == 0 {
		return nil
	}
	return &state.FormReport{Inputs: r.formInputs(fields), Errors: clean, Summary: summary.String()}
}

func (r *Runtime) storeFormState(id string, form *state.FormState) {
	s := r.State[id]
	if s.Primitive == nil {
		s.Primitive = &state.PrimitiveState{}
	}
	s.Primitive.Form = form
}

func (r *Runtime) publishFormReport(id string, fields []*widgets.Node, report *state.FormReport) {
	if report == nil {
		if s := r.State[id]; s.Primitive != nil {
			s.Primitive.Form = nil
		}
		return
	}
	r.storeFormState(id, &state.FormState{Report: report})
	for _, field := range fields {
		if report.Errors[field.ID] != "" && widgets.Focusable(field) && r.OverlayIndex().InScope(field) {
			r.stagedFocus = &focusIntent{id: field.ID}
			return
		}
	}
}

func (r *Runtime) writableForm() error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	return nil
}

func (r *Runtime) BeginFormValidation(id string) (string, error) {
	if err := r.writableForm(); err != nil {
		return "", err
	}
	n := r.Nodes[id]
	if n == nil || n.Type != "form" || widgets.Hidden(n) || widgets.Flag(n, "disabled") {
		return "", errors.New("form unavailable")
	}
	revision := r.Revision
	if r.inAction {
		revision++
	}
	ticket := strconv.FormatUint(formValidationSequence.Add(1), 10)
	request := &state.FormRequest{Ticket: ticket, Revision: revision, Inputs: r.formInputs(r.formFields(n))}
	r.storeFormState(id, &state.FormState{Request: request, Report: widgets.FormReport(n, r.Data, r.State)})
	return ticket, nil
}

func (r *Runtime) ApplyFormValidation(id, ticket string, messages map[string]string) (bool, error) {
	if err := r.writableForm(); err != nil {
		return false, err
	}
	n, s := r.Nodes[id], r.State[id]
	if n == nil || n.Type != "form" || widgets.Hidden(n) || widgets.Flag(n, "disabled") || s == nil || s.Primitive == nil || s.Primitive.Form == nil {
		return false, nil
	}
	request := s.Primitive.Form.Request
	if request == nil || request.Ticket != ticket || request.Revision != r.Revision {
		return false, nil
	}
	fields := r.formFields(n)
	if len(fields) != len(request.Inputs) {
		return false, nil
	}
	for i, field := range fields {
		if request.Inputs[i] != widgets.FormInput(field, r.Data) {
			return false, nil
		}
	}
	if err := validateFormMessages(request.Inputs, messages); err != nil {
		return false, err
	}
	var report *state.FormReport
	if len(messages) != 0 {
		report = r.formReport(fields, func(field *widgets.Node) string { return messages[field.ID] })
	}
	err := r.Batch(func() error {
		r.publishFormReport(id, fields, report)
		return nil
	})
	return err == nil, err
}

func validateFormMessages(fields []state.FormInput, messages map[string]string) error {
	if len(messages) > len(fields) {
		return errors.New("validation errors reference unknown form fields")
	}
	remaining := core.MaxText
	matched := 0
	for _, field := range fields {
		if message, ok := messages[field.ID]; ok {
			remaining -= len(field.ID) + len(message) + 3
			matched++
		}
	}
	if remaining < 0 {
		return fmt.Errorf("form validation errors exceed %d bytes", core.MaxText)
	}
	if matched != len(messages) {
		return errors.New("validation errors reference unknown form fields")
	}
	return nil
}
