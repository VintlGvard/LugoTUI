package core

import "testing"

func TestKeyBindingRegistryAndCloneSafety(t *testing.T) {
	keys := []string{"ctrl+p", "f1"}
	b1 := NewKeyBinding(keys, "palette", "Command Palette").WithCategory("Navigation")
	keys[0] = "mutated"
	if b1.Keys[0] != "ctrl+p" || !b1.Enabled || b1.Category != "Navigation" {
		t.Fatalf("unexpected keybinding state: %+v", b1)
	}
	b2 := NewKeyBinding([]string{"ctrl+c"}, "interrupt", "Cancel").WithCategory("Session").WithEnabled(false)

	reg := NewKeyBindingRegistry(b1, b2)
	if len(reg.All()) != 2 {
		t.Fatalf("expected 2 bindings, got %d", len(reg.All()))
	}
	if len(reg.EnabledBindings()) != 1 {
		t.Fatalf("expected 1 enabled binding, got %d", len(reg.EnabledBindings()))
	}
	if nav := reg.ByCategory("Navigation"); len(nav) != 1 || nav[0].Action != "palette" {
		t.Fatalf("unexpected ByCategory(Navigation): %+v", nav)
	}
	km := reg.Keymap()
	if km["ctrl+p"] != "palette" || km["f1"] != "palette" || km["ctrl+c"] != "" {
		t.Fatalf("unexpected registry keymap: %+v", km)
	}
	if !reg.SetEnabled("interrupt", true) {
		t.Fatal("expected SetEnabled(interrupt, true) to report change")
	}
	if km2 := reg.Keymap(); km2["ctrl+c"] != "interrupt" {
		t.Fatalf("expected enabled interrupt in keymap: %+v", km2)
	}
}
