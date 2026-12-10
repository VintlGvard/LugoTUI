package core

import "slices"

type KeyBinding struct {
	Keys        []string
	Description string
	Action      string
	Category    string
	Enabled     bool
}

func NewKeyBinding(keys []string, action, description string) KeyBinding {
	return KeyBinding{
		Keys:        slices.Clone(keys),
		Description: description,
		Action:      action,
		Enabled:     true,
	}
}

func (b KeyBinding) WithCategory(category string) KeyBinding {
	b.Category = category
	return b
}

func (b KeyBinding) WithEnabled(enabled bool) KeyBinding {
	b.Enabled = enabled
	return b
}

func (b KeyBinding) Clone() KeyBinding {
	b.Keys = slices.Clone(b.Keys)
	return b
}

type KeyBindingRegistry struct {
	bindings []KeyBinding
}

func NewKeyBindingRegistry(bindings ...KeyBinding) *KeyBindingRegistry {
	reg := &KeyBindingRegistry{}
	reg.Register(bindings...)
	return reg
}

func (r *KeyBindingRegistry) Register(bindings ...KeyBinding) {
	if r == nil || len(bindings) == 0 {
		return
	}
	for _, b := range bindings {
		r.bindings = append(r.bindings, b.Clone())
	}
}

func (r *KeyBindingRegistry) SetEnabled(action string, enabled bool) bool {
	if r == nil || action == "" {
		return false
	}
	changed := false
	for i := range r.bindings {
		if r.bindings[i].Action == action {
			r.bindings[i].Enabled = enabled
			changed = true
		}
	}
	return changed
}

func (r *KeyBindingRegistry) All() []KeyBinding {
	if r == nil || len(r.bindings) == 0 {
		return nil
	}
	out := make([]KeyBinding, len(r.bindings))
	for i, b := range r.bindings {
		out[i] = b.Clone()
	}
	return out
}

func (r *KeyBindingRegistry) EnabledBindings() []KeyBinding {
	if r == nil || len(r.bindings) == 0 {
		return nil
	}
	var out []KeyBinding
	for _, b := range r.bindings {
		if b.Enabled {
			out = append(out, b.Clone())
		}
	}
	return out
}

func (r *KeyBindingRegistry) ByCategory(category string) []KeyBinding {
	if r == nil || len(r.bindings) == 0 {
		return nil
	}
	var out []KeyBinding
	for _, b := range r.bindings {
		if b.Category == category {
			out = append(out, b.Clone())
		}
	}
	return out
}

func (r *KeyBindingRegistry) Keymap() map[string]string {
	if r == nil || len(r.bindings) == 0 {
		return nil
	}
	km := make(map[string]string)
	for _, b := range r.bindings {
		if !b.Enabled || b.Action == "" {
			continue
		}
		for _, k := range b.Keys {
			if k != "" {
				if _, exists := km[k]; !exists {
					km[k] = b.Action
				}
			}
		}
	}
	return km
}

func (r *KeyBindingRegistry) Clone() *KeyBindingRegistry {
	if r == nil {
		return nil
	}
	return NewKeyBindingRegistry(r.bindings...)
}
