package tuitest

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotSelectPortalChoiceAndRollback(t *testing.T) {
	opts := []tui.ChoiceOption{{Value: "basic", Label: "Basic"}, {Value: "locked", Label: "Locked", Disabled: true}, {Value: "pro", Label: "Про 𠮷"}}
	goView := tui.Column(tui.Text("background").Height(7), tui.Scroll(tui.Select("plan", opts...).SetID("choice").Filterable(true).OnChange("change")).Height(1))
	luaView := `return {view=ui.column {ui.text {text="background",height=7}, ui.scroll {id="clip",height=1,
  ui.select {id="choice",bind="plan",filterable=true,on_change="change",options={
    {value="basic",label="Basic"}, {value="locked",label="Locked",disabled=true}, {value="pro",label="Про 𠮷"}
  }}
}}}`
	for _, tc := range []struct {
		name string
		view Option
	}{{"Go", WithView(goView)}, {"Lua", WithSource(luaView)}} {
		t.Run(tc.name, func(t *testing.T) {
			var changes []string
			reject := true
			p := New(t, tc.view, WithSize(26, 9), WithClock(tui.NewVirtualClock(time.Time{})), WithState("plan", "basic"), WithHandlers(map[string]tui.ActionHandler{
				"change": func(_ *tui.Runtime, payload any) error {
					if reject {
						reject = false
						return errors.New("reject first choice")
					}
					changes = append(changes, payload.(map[string]any)["value"].(string))
					return nil
				},
			}))
			p.AssertContains("Basic")
			p.ClickAt(2, 7)
			if bounds, ok := p.Bounds(p.Focus()); p.Focus() == "choice" || !ok || bounds.Y >= 7 {
				t.Fatalf("focus not trapped in popup: %q", p.Focus())
			}
			p.AssertContains("Locked")
			for i, line := range strings.Split(p.Text(), "\n") {
				if strings.Contains(line, "Locked") && i >= 7 {
					t.Fatalf("popup did not flip out of parent clip: row %d", i)
				}
			}
			p.Press("Down")
			p.Press("Enter")
			p.AssertContains("reject first choice")
			if p.Focus() == "choice" {
				t.Fatal("rejected choice closed the popup")
			}
			p.Press("Esc")
			p.AssertFocus("choice")
			p.AssertContains("Basic")
			p.Press("Enter")
			p.Press("П")
			p.Resize(18, 8)
			p.AssertContains("Про")
			p.Press("Enter")
			p.AssertFocus("choice")
			p.AssertContains("Про")
			if !reflect.DeepEqual(changes, []string{"pro"}) {
				t.Fatalf("accepted changes = %v", changes)
			}
		})
	}
}

func TestPilotSelectPopupInheritsCriticalLayer(t *testing.T) {
	trigger := tui.Select("plan", tui.ChoiceOption{Value: "basic"}, tui.ChoiceOption{Value: "locked", Disabled: true}, tui.ChoiceOption{Value: "pro"}).SetID("choice")
	p := New(t, WithSize(24, 9), WithClock(tui.NewVirtualClock(time.Time{})), WithState("plan", "basic"),
		WithView(tui.Column(tui.Modal("parent", "Critical", trigger).Layer(tui.LayerCritical).Size(18, 4))))
	p.AssertFocus("choice")
	p.Press("Enter")
	popup, ok := p.Bounds(p.Focus())
	if !ok || p.Focus() == "choice" {
		t.Fatalf("popup is not the top scope: %q", p.Focus())
	}
	p.ClickAt(popup.X+1, popup.Y+2)
	if p.Focus() == "choice" {
		t.Fatal("disabled option closed popup")
	}
	p.ClickAt(popup.X+1, popup.Y+3)
	p.AssertFocus("choice")
	p.AssertContains("pro")
}
