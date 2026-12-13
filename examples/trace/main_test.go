package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	lugo "github.com/VintlGvard/LugoTUI"
	"github.com/VintlGvard/LugoTUI/tuitest"
)

func TestTraceReload(t *testing.T) {
	source, err := os.ReadFile("trace.lua")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "trace.lua")
	write := func(layout string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(layout), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(string(source))
	p := tuitest.New(t, tuitest.WithAppFile("trace.lua"), tuitest.WithSize(42, 13),
		tuitest.WithProgramOption(lugo.WithLuaRoot(filepath.Dir(path)), lugo.WithHotReloadInterval(0), lugo.WithSlot("note", note)))
	const draft = "Check connection pool"
	p.Type(draft)
	check := func(frame string) {
		t.Helper()
		p.Drain()
		p.AssertFocus("draft")
		p.AssertContains(draft)
		p.AssertGolden(frame)
	}
	check("overview")
	write(strings.Replace(string(source), "details = false", "details = true", 1))
	if err := p.Program().Reload(); err != nil {
		t.Fatal(err)
	}
	check("details")
	p.AssertContains("Database")
	write(`error("Bad layout")`)
	if err := p.Program().Reload(); err == nil || !strings.Contains(err.Error(), "Bad layout") {
		t.Fatalf("expected Lua initialization error, got %v", err)
	}
	check("rejected")
	p.AssertContains("Database")
	p.Type("?")
	p.AssertContains(draft + "?")
}
