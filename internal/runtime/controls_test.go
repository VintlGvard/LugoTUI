package runtime

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestToggleInitialModelAndLocalStateOwnership(t *testing.T) {
	r, err := LoadNode(widgets.Column(
		widgets.Checkbox("bound", "Bound").SetID("bound").Checked(true),
		widgets.Switch("", "Local").SetID("local").Checked(false),
	), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if r.Data["bound"] != true {
		t.Fatalf("bound default is not boolean true: %#v", r.Data["bound"])
	}
	if err := r.SetFocus("local"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0)); err != nil {
		t.Fatal(err)
	}
	value := func() any {
		ctx := r.visualContext()
		return ctx.ControlValue(r.Nodes["local"], "checked")
	}
	if err := r.Patch("local", map[string]any{"label": "Renamed"}); err != nil || value() != true {
		t.Fatalf("unrelated patch lost local value: %v, %v", value(), err)
	}
	if err := r.Patch("local", map[string]any{"checked": true}); err != nil {
		t.Fatal(err)
	}
	if err := r.Patch("local", map[string]any{"checked": false}); err != nil || value() != false {
		t.Fatalf("returning to a previous declaration resurrected local state: %v, %v", value(), err)
	}
}

func TestSelectRejectsMutationOfGeneratedList(t *testing.T) {
	r, err := LoadNode(widgets.Select("").SetID("select"), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	id := r.Root.Children[0].ID
	if err := r.Patch(id, map[string]any{"modal": false}); err == nil {
		t.Fatal("patch changed the popup's internal modality")
	}
	if err := r.Replace(id, widgets.Text("replacement")); err == nil || !widgets.IsSelectPopup(r.Root.Children[0]) {
		t.Fatalf("replace changed the popup: %v", err)
	}
}

func TestTabsHideAnchoredPopupAndRetainPaneIdentity(t *testing.T) {
	r, err := LoadNode(widgets.Tabs(
		widgets.Tab("first", "First", widgets.Select("", core.ChoiceOption{Value: "choice"}).SetID("picker")),
		widgets.Tab("second", "Second", widgets.Text("Body")),
	).Bind("current").Active("first").SetID("tabs"), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	if err := r.Layout(30, 8); err != nil {
		t.Fatal(err)
	}
	if err := r.SetFocus("picker"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0)); err != nil || r.modalID == "" {
		t.Fatalf("popup not activated: %v", err)
	}
	if err := r.Set("current", "second"); err != nil {
		t.Fatal(err)
	}
	if r.modalID != "" || r.Focus != "tabs" || r.Nodes["first"].Rect.W != 0 {
		t.Fatalf("inactive pane owns the scope: focus=%q, modal=%q", r.Focus, r.modalID)
	}
	if err := r.Patch("second", map[string]any{"disabled": true}); err != nil {
		t.Fatal(err)
	}
	if !widgets.Hidden(r.Nodes["second"]) || widgets.Hidden(r.Nodes["first"]) || r.Data["current"] != "second" {
		t.Fatal("disabled declaration did not invalidate the cached choice")
	}
}

func BenchmarkControlToggle(b *testing.B) {
	for _, tc := range []struct{ name, bind string }{{"local", ""}, {"bound", "flag"}} {
		b.Run(tc.name, func(b *testing.B) {
			r, err := LoadNode(widgets.Checkbox(tc.bind, "Enabled").SetID("flag"), nil, nil, false)
			if err != nil {
				b.Fatal(err)
			}
			defer r.Close()
			if err := r.Layout(20, 2); err != nil {
				b.Fatal(err)
			}
			press := tcell.NewEventKey(tcell.KeyEnter, 0, 0)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := r.Key(press); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
