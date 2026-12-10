package terminal

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestExtendedKeyModifiersAndEnterDisambiguation(t *testing.T) {
	plainEnter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	shiftEnter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModShift)
	altEnter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModAlt)
	ctrlEnter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModCtrl)
	ctrlShiftEnter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModCtrl|tcell.ModShift)

	if !KeyMatches("enter", plainEnter) {
		t.Fatal("enter must match plain Enter")
	}
	for _, ev := range []*tcell.EventKey{shiftEnter, altEnter, ctrlEnter, ctrlShiftEnter} {
		if KeyMatches("enter", ev) {
			t.Fatalf("plain enter must not match modified %s", ev.Name())
		}
	}
	if !KeyMatches("shift+enter", shiftEnter) || KeyMatches("shift+enter", plainEnter) {
		t.Fatal("shift+enter matching mismatch")
	}
	if !KeyMatches("alt+enter", altEnter) || KeyMatches("alt+enter", ctrlEnter) {
		t.Fatal("alt+enter matching mismatch")
	}
	if !KeyMatches("ctrl+enter", ctrlEnter) || KeyMatches("ctrl+enter", shiftEnter) {
		t.Fatal("ctrl+enter matching mismatch")
	}
	if !KeyMatches("ctrl+shift+enter", ctrlShiftEnter) {
		t.Fatal("ctrl+shift+enter matching failed")
	}

	if !KeyMatches("shift+tab", tcell.NewEventKey(tcell.KeyBacktab, 0, tcell.ModNone)) {
		t.Fatal("shift+tab must match KeyBacktab")
	}
	if !KeyMatches("shift+tab", tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModShift)) {
		t.Fatal("shift+tab must match KeyTab+ModShift")
	}
	if !KeyMatches("ctrl+j", tcell.NewEventKey(tcell.KeyCtrlJ, 0, tcell.ModCtrl)) {
		t.Fatal("ctrl+j must match KeyCtrlJ")
	}

	superK := tcell.NewEventKey(tcell.KeyRune, 'k', tcell.ModMeta)
	hyperK := tcell.NewEventKey(tcell.KeyRune, 'k', tcell.ModHyper)
	if !KeyMatches("super+k", superK) || !KeyMatches("meta+k", superK) {
		t.Fatal("super/meta+k must match ModMeta rune")
	}
	if KeyMatches("super+k", tcell.NewEventKey(tcell.KeyRune, 'k', tcell.ModNone)) {
		t.Fatal("super+k must not match plain k")
	}
	if !KeyMatches("hyper+k", hyperK) || KeyMatches("hyper+k", superK) {
		t.Fatal("hyper+k matching mismatch")
	}

	if !KeyMatches("ctrl+left", tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModCtrl)) {
		t.Fatal("ctrl+left failed")
	}
	if !KeyMatches("alt+backspace", tcell.NewEventKey(tcell.KeyBackspace, 0, tcell.ModAlt)) {
		t.Fatal("alt+backspace failed")
	}
	if !KeyMatches("й", tcell.NewEventKey(tcell.KeyRune, 'й', tcell.ModNone)) {
		t.Fatal("unicode rune match failed")
	}
	if ValidKeyPattern("") || ValidKeyPattern("ctrl+") || ValidKeyPattern("bogus") {
		t.Fatal("invalid patterns must not validate")
	}
}

func TestExtendedKeysCapabilityDetection(t *testing.T) {
	if !DefaultCapabilities().ExtendedKeys {
		t.Fatal("DefaultCapabilities should mark ExtendedKeys")
	}
	if UnknownCapabilities().ExtendedKeys {
		t.Fatal("UnknownCapabilities must not claim ExtendedKeys")
	}
	sim := tcell.NewSimulationScreen("UTF-8")
	_ = sim.Init()
	defer sim.Fini()
	if !DetectCapabilities(sim).ExtendedKeys {
		t.Fatal("SimulationScreen should report ExtendedKeys")
	}
	scr := fakeCapScreen{colors: 256, chars: "UTF-8", hasTty: true}
	vt := DetectCapabilitiesWithEnv(scr, envLookup(map[string]string{"TERM": "vt100"}))
	if vt.ExtendedKeys {
		t.Fatalf("vt100 should not claim ExtendedKeys: %+v", vt)
	}
	kitty := DetectCapabilitiesWithEnv(scr, envLookup(map[string]string{"TERM": "xterm-kitty"}))
	if !kitty.ExtendedKeys {
		t.Fatalf("kitty should report ExtendedKeys: %+v", kitty)
	}
}
