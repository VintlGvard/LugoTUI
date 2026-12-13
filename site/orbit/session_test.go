package main

import (
	"os"
	"strings"
	"testing"
)

func TestOrbitFlight(t *testing.T) {
	source, err := os.ReadFile("../../examples/orbit/relay.lua")
	if err != nil {
		t.Fatal(err)
	}
	s, err := start(string(source))
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	before := s.frame()
	if before.Focus == "" || !strings.Contains(before.Text, "█") {
		t.Fatalf("no focus or planet: %s", before.Text)
	}
	for _, v := range []string{"h", "hi", "hi λ", "hi λ!"} {
		if err := s.typeLog(v); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.reload(`ui.column { ui.slot("log"), ui.slot("signal", {grow = 1}) }`); err != nil {
		t.Fatal(err)
	}
	if err := s.resize(46); err != nil {
		t.Fatal(err)
	}
	after := s.frame()
	if after.Focus != before.Focus || !strings.Contains(after.Text, "hi λ!") || !strings.Contains(after.Text, "68 69 20 CE BB 21") || after.Y >= before.Y {
		t.Fatalf("reload: %#v -> %s (%d, %s)", before.Focus, after.Text, after.Y, after.Focus)
	}
	if err := s.reload(`ui.column { ui.slot("log"), ui.slot("unknown") }`); err == nil {
		t.Fatal("missing slot should fail at runtime")
	}
	if got := s.frame(); got.Text != after.Text || got.Focus != before.Focus {
		t.Fatal("runtime rollback lost the last working view")
	}
	if err := s.typeLog("hi λ!Я"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s.frame().Text, "21 D0 AF") {
		t.Fatal("canvas did not react to input after rollback")
	}
}

func TestClosedGrammar(t *testing.T) {
	for _, bad := range []string{
		`ui.column { ui.slot("log") } while true do end`,
		`ui.column { ui.slot("log"), ui.text { text = os.getenv("HOME") } }`,
		`ui.column { ui.slot("log"), ui.text { text = "a" .. "b" } }`,
		`ui.column { ui.slot("log"), ui.slot("log") }`,
		`ui.column { ui.slot("log"), ui.slot("log", {grow = 2}) }`,
		`ui.column { ui.slot("planet") }`,
		`ui.column { ui.slot("log"), require("io") }`,
		`ui.column { ui.slot("log"), ui.text { text = "a\" } }`,
		`ui.column { ui.slot("log"), ui.text { text = "` + strings.Repeat("x", 2048) + `" } }`,
		strings.Repeat("(", 1024),
	} {
		if allowed(bad) {
			t.Errorf("accepted: %.70s", bad)
		}
	}
}
