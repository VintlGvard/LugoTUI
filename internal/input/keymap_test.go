package input

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestCompiledKeymapPriorityAndAliases(t *testing.T) {
	km := map[string]string{
		"ctrl+p": "palette_lower",
		"Ctrl-P": "palette_upper",
		"return": "submit_alias",
		"space":  "toggle_space",
		"f1":     "help",
	}
	ck := CompileKeymapString(km)
	if ck == nil || ck.Len() != 5 {
		t.Fatalf("unexpected compiled keymap len: %v", ck)
	}

	evCtrlP := tcell.NewEventKey(tcell.KeyCtrlP, 0, tcell.ModCtrl)
	if got := ck.Match(evCtrlP); got != "palette_upper" {
		t.Fatalf("expected lexicographic priority Ctrl-P -> palette_upper, got %q", got)
	}
	if got := MatchKeymapString(km, evCtrlP); got != "palette_upper" {
		t.Fatalf("MatchKeymapString mismatch: got %q", got)
	}

	evCtrlPNoMod := tcell.NewEventKey(tcell.KeyCtrlP, 0, tcell.ModNone)
	if got := ck.Match(evCtrlPNoMod); got != "palette_upper" {
		t.Fatalf("Ctrl-P without ModCtrl bit failed: got %q", got)
	}

	evEnter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	if got := ck.Match(evEnter); got != "submit_alias" {
		t.Fatalf("return alias failed: got %q", got)
	}

	evSpace := tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModNone)
	if got := ck.Match(evSpace); got != "toggle_space" {
		t.Fatalf("space alias failed: got %q", got)
	}

	kmAny := map[string]any{
		"Alt+Rune[x]": "alt_rune_x",
		"Rune[-]":     "minus",
		"invalid":     123,
	}
	ckAny := CompileKeymapAny(kmAny)
	if ckAny == nil || ckAny.Len() != 2 {
		t.Fatalf("unexpected CompileKeymapAny len: %v", ckAny)
	}
	evAltX := tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModAlt)
	if got := ckAny.Match(evAltX); got != "alt_rune_x" {
		t.Fatalf("Alt+Rune[x] failed: got %q", got)
	}
	if got := MatchKeymapAny(kmAny, evAltX); got != "alt_rune_x" {
		t.Fatalf("MatchKeymapAny Alt+Rune[x] failed: got %q", got)
	}
}

func TestScopeKeymapActionCombinedPrecedence(t *testing.T) {
	root := widgets.Column().SetID("root").Key("enter", "root_enter").Key("q", "root_q")
	appKm := map[string]string{"enter": "app_enter"}
	evEnter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	if got := ScopeKeymapAction(root, root, appKm, evEnter); got != "app_enter" {
		t.Fatalf("app keymap should override root.Props keymap for same key: got %q", got)
	}
	evQ := tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone)
	if got := ScopeKeymapAction(root, root, appKm, evQ); got != "root_q" {
		t.Fatalf("expected root fallback q -> root_q, got %q", got)
	}

	if !core.Finite(1) {
		t.Fatal("unreachable")
	}
}
