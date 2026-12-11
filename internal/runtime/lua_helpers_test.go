package runtime

import (
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/gdamore/tcell/v2"
)

func TestLuaRuntimeHelperValidation(t *testing.T) {
	r, err := Load(`
local ui = require("ui")
return { view = ui.viewport{ id = "log", height = 2, text = "a\nb\nc\nd" },
  actions = {
    bottom = function() ui.scroll_to_bottom("log") end,
    probe = function() ui.set("bottom", ui.is_at_bottom("log")); ui.set("chord", ui.pending_chord()) end,
    bad_target = function() ui.set("invalid", true); ui.is_at_bottom("missing") end,
    bad_offset = function() ui.scroll_to("log", 1.5) end,
    bad_id = function() ui.scroll_to_bottom(12) end,
  },
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Resize(20, 6); err != nil {
		t.Fatal(err)
	}
	if err := r.Action("bottom", nil); err != nil {
		t.Fatal(err)
	}
	if err := r.Resize(20, 6); err != nil {
		t.Fatal(err)
	}
	if err := r.Action("probe", nil); err != nil || r.Data["bottom"] != true || r.Data["chord"] != "" {
		t.Fatalf("helper values: %v, %#v", err, r.Data)
	}
	for action, want := range map[string]string{"bad_target": "not a scroll container", "bad_offset": "integer", "bad_id": "string"} {
		if err := r.Action(action, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", action, err)
		}
	}
	if r.Data["invalid"] != nil {
		t.Fatal("invalid helper call committed a model write")
	}
}

func TestLuaPendingChordMatchesGoAndVirtualClock(t *testing.T) {
	r, err := Load(`
local ui = require("ui")
return { view = ui.text{ text = "idle" }, keymap = { ["g g"] = "read" },
  actions = { read = function() ui.set("prefix", ui.pending_chord()) end } }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	clock := core.NewVirtualClock(time.Unix(1, 0))
	r.SetClock(clock)
	if err := r.Key(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	pending := r.PendingChord()
	if err := r.Action("read", nil); err != nil || pending != "g" || r.Data["prefix"] != pending {
		t.Fatalf("pending chord %q, Lua %v, error %v", pending, r.Data["prefix"], err)
	}
}
