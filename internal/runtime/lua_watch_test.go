package runtime

import (
	"errors"
	"strings"
	"testing"
)

func TestLuaWatchCommittedBatchAndRollback(t *testing.T) {
	r, err := Load(`
local ui = require("ui")
local calls = 0
return {
  view = ui.text{ id = "root", text = "start" },
  watch = {
    count = function(old, new)
      calls = calls + 1
      ui.set("report", tostring(old) .. ":" .. tostring(new) .. ":" .. calls)
      if new == 3 then host.dispatch("discard"); ui.patch("missing", { text = "bad" }) end
      if new == 4 then ui.set("count", 5) end
    end,
    extra = function(old, new)
      assert(new == 6 and old == nil)
      ui.set("order", ui.get("report"))
    end,
  },
  actions = {
    failed = function() ui.set("count", 8); error("failed action") end,
    set_count = function() ui.set("count", 7) end,
  },
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Batch(func() error {
		return errors.Join(r.Set("count", 1), r.Set("count", 2), r.Set("extra", 6))
	}); err != nil {
		t.Fatal(err)
	}
	if r.Data["order"] != "nil:2:1" || r.Data["report"] != "nil:2:1" {
		t.Fatalf("watch order or values: %#v", r.Data)
	}
	if err := r.Action("failed", nil); err == nil || r.Data["count"] != 2 || r.Data["report"] != "nil:2:1" {
		t.Fatalf("failed action was observed: %v, %#v", err, r.Data)
	}
	for _, value := range []int{3, 4} {
		err := r.Set("count", value)
		if err == nil || !strings.Contains(err.Error(), "action committed; watch") {
			t.Fatalf("watch %d did not report after-commit failure: %v", value, err)
		}
		if r.Data["count"] != value || r.Data["report"] != "nil:2:1" || len(r.Events) != 0 {
			t.Fatalf("watch %d committed partial work: %#v, %#v", value, r.Data, r.Events)
		}
	}
	if err := r.Action("set_count", nil); err != nil {
		t.Fatal(err)
	}
	if r.Data["report"] != "4:7:2" {
		t.Fatalf("Lua watch upvalue was not rolled back: %#v", r.Data)
	}
	if err := r.Set("count", nil); err != nil || r.Data["report"] != "7:nil:3" {
		t.Fatalf("deletion not observed: %v, %#v", err, r.Data)
	}
}

func TestLuaWatchBoundEditObservesFinalValueOnce(t *testing.T) {
	r, err := Load(`
local ui = require("ui")
return {
  view = ui.input{ id = "editor", bind = "name", on_change = "normalize" },
  watch = { name = function(old, new) ui.set("report", old .. ":" .. new) end },
  actions = { normalize = function(event) ui.set("name", string.upper(event.value)) end },
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	next := *r.State["editor"]
	next.Value = "a"
	if err := r.changed(r.Nodes["editor"], &next); err != nil || r.Data["report"] != ":A" {
		t.Fatalf("bound value: %v, %#v", err, r.Data)
	}
}
