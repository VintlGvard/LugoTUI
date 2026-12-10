package runtime

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestFormValidationTicketsAndRollback(t *testing.T) {
	r, err := LoadNode(widgets.Form(
		widgets.Input("name").SetID("name"),
		widgets.Input("secret").SetID("secret").Echo("password"),
		widgets.FieldError("secret").SetID("error"), widgets.FormSummary().SetID("summary"),
		widgets.FormCancel("Cancel").SetID("cancel"),
	).SetID("form"), map[string]any{"name": "Ada", "secret": "private-value"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	if err := r.Layout(36, 12); err != nil {
		t.Fatal(err)
	}
	begin := func() string {
		t.Helper()
		ticket, err := r.BeginFormValidation("form")
		if err != nil || ticket == "" {
			t.Fatalf("begin: %q %v", ticket, err)
		}
		return ticket
	}
	apply := func(ticket string, messages map[string]string, want bool) {
		t.Helper()
		if applied, err := r.ApplyFormValidation("form", ticket, messages); err != nil || applied != want {
			t.Fatalf("apply: got %t %v, want %t", applied, err, want)
		}
	}
	old, current := begin(), begin()
	apply(old, nil, false)
	if _, err := r.ApplyFormValidation("form", current, map[string]string{"unknown": "Error"}); err == nil {
		t.Fatal("unknown field accepted")
	}
	rollback := errors.New("rollback")
	var rolledBack string
	if err := r.Batch(func() error {
		rolledBack = begin()
		return rollback
	}); !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	apply(rolledBack, nil, false)
	messages := map[string]string{"secret": "private-value is rejected"}
	apply(current, messages, true)
	messages["secret"] = "caller mutation"
	apply(current, nil, false)
	if err := r.Layout(36, 12); err != nil {
		t.Fatal(err)
	}
	ctx := r.visualContext()
	if r.Focus != "secret" || ctx.Text(r.Nodes["error"]) != "Invalid value" || ctx.Text(r.Nodes["summary"]) != "secret: Invalid value" {
		t.Fatalf("report/focus not committed or exposed private text: focus=%q summary=%q", r.Focus, ctx.Text(r.Nodes["summary"]))
	}
	stale := begin()
	for _, name := range []string{"Changed", "Ada"} {
		if err := r.Set("name", name); err != nil {
			t.Fatal(err)
		}
	}
	apply(stale, nil, false)
	cancelled := begin()
	if err := r.SetFocus("cancel"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0)); err != nil {
		t.Fatal(err)
	}
	apply(cancelled, nil, false)
	if err := r.Layout(36, 12); err != nil {
		t.Fatal(err)
	}
	if ctx := r.visualContext(); ctx.Text(r.Nodes["summary"]) != "" || r.Data["secret"] != "private-value" {
		t.Fatal("cancel did not clear report or discarded edited data")
	}
}

func TestFormReportInvalidatesWhenFieldBecomesMasked(t *testing.T) {
	r, err := LoadNode(widgets.Form(
		widgets.Input("field").SetID("field"), widgets.FieldError("field").SetID("error"), widgets.FormSummary().SetID("summary"),
	).SetID("form"), map[string]any{"field": "private-value"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	ticket, err := r.BeginFormValidation("form")
	if err != nil {
		t.Fatal(err)
	}
	if applied, err := r.ApplyFormValidation("form", ticket, map[string]string{"field": "private-value is rejected"}); err != nil || !applied {
		t.Fatalf("plain validation: %t %v", applied, err)
	}
	if err := r.Layout(40, 8); err != nil {
		t.Fatal(err)
	}
	if ctx := r.visualContext(); !strings.Contains(ctx.Text(r.Nodes["summary"]), "private-value") {
		t.Fatal("test did not mount the original report")
	}
	if err := r.Patch("field", map[string]any{"echo": "password"}); err != nil {
		t.Fatal(err)
	}
	if err := r.Layout(40, 8); err != nil {
		t.Fatal(err)
	}
	ctx := r.visualContext()
	if strings.Contains(ctx.Text(r.Nodes["error"])+ctx.Text(r.Nodes["summary"]), "private-value") {
		t.Fatal("previous report exposed text after masking the field")
	}
}

func TestFormSubmitFailureRollsBackAndMasksDiagnostic(t *testing.T) {
	abort := errors.New("failed for a private value")
	r, err := LoadNode(widgets.Form(
		widgets.Input("password").SetID("password").Echo("password"), widgets.FormSubmit("Save").SetID("save"),
	).SetID("form").OnSubmit("save"), map[string]any{"password": "private-value"}, map[string]func(*Runtime, map[string]any) error{
		"save": func(r *Runtime, payload map[string]any) error {
			if len(payload) != 1 || payload["id"] != "form" || r.Data["password"] != "private-value" {
				return errors.New("unexpected submit payload")
			}
			if err := r.Set("saved", true); err != nil {
				return err
			}
			return abort
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	if err := r.SetFocus("save"); err != nil {
		t.Fatal(err)
	}
	revision := r.Revision
	err = r.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	if !errors.Is(err, abort) || strings.Contains(err.Error(), "private") || r.Data["saved"] != nil || r.Revision != revision {
		t.Fatalf("failed submit committed or leaked: %v, revision=%d", err, r.Revision)
	}
}

func TestFormValidatesOnlyActiveFieldsItOwns(t *testing.T) {
	r, err := LoadNode(widgets.Form(
		widgets.Tabs(
			widgets.Tab("primary", "Primary", widgets.Checkbox("accept", "Accept").SetID("accept").Required(true)),
			widgets.Tab("secondary", "Secondary", widgets.Input("inactive").SetID("inactive").Required(true)),
		).Active("primary").Height(3),
		widgets.Column(widgets.Input("disabled").SetID("disabled").Required(true)).Disabled(true),
		widgets.Form(widgets.Input("nested").SetID("nested").Required(true)).SetID("nested_form"),
		widgets.FormSummary().SetID("summary"), widgets.FormSubmit("Save").SetID("save"),
	).SetID("form"), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	if err := r.Layout(40, 12); err != nil {
		t.Fatal(err)
	}
	if err := r.SetFocus("save"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if err := r.Layout(40, 12); err != nil {
		t.Fatal(err)
	}
	ctx := r.visualContext()
	if got := ctx.Text(r.Nodes["summary"]); got != "accept: Required" || r.Focus != "accept" {
		t.Fatalf("form escaped its active fields: summary=%q focus=%q", got, r.Focus)
	}
}

func BenchmarkFormValidation(b *testing.B) {
	children := make([]*widgets.Node, 0, 33)
	for i := range 32 {
		id := fmt.Sprintf("field_%d", i)
		children = append(children, widgets.Input(id).SetID(id).Required(true))
	}
	children = append(children, widgets.FormSummary())
	r, err := LoadNode(widgets.Form(children...).SetID("form"), nil, nil, false)
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()
	fields := r.formFields(r.Root)
	report := r.formReport(fields, r.validateFormField)
	r.storeFormState("form", &state.FormState{Report: report})
	r.syncLayoutText()
	b.Run("retained", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if r.syncLayoutText() {
				b.Fatal("unchanged report invalidated layout")
			}
		}
	})
	b.Run("validate", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if r.formReport(fields, r.validateFormField) == nil {
				b.Fatal("missing report")
			}
		}
	})
}
