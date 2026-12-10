package input

import (
	"sort"

	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

type CompiledEntry struct {
	Pattern string
	Spec    terminal.KeySpec
	Action  string
}

type CompiledKeymap struct {
	entries []CompiledEntry
}

func CompileKeymapString(km map[string]string) *CompiledKeymap {
	if len(km) == 0 {
		return nil
	}
	entries := make([]CompiledEntry, 0, len(km))
	for pattern, action := range km {
		if pattern == "" || action == "" {
			continue
		}
		entries = append(entries, CompiledEntry{
			Pattern: pattern,
			Spec:    terminal.ParseKeySpec(pattern),
			Action:  action,
		})
	}
	if len(entries) == 0 {
		return nil
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Pattern < entries[j].Pattern
	})
	return &CompiledKeymap{entries: entries}
}

func CompileKeymapAny(km map[string]any) *CompiledKeymap {
	if len(km) == 0 {
		return nil
	}
	entries := make([]CompiledEntry, 0, len(km))
	for pattern, raw := range km {
		action, ok := raw.(string)
		if !ok || pattern == "" || action == "" {
			continue
		}
		entries = append(entries, CompiledEntry{
			Pattern: pattern,
			Spec:    terminal.ParseKeySpec(pattern),
			Action:  action,
		})
	}
	if len(entries) == 0 {
		return nil
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Pattern < entries[j].Pattern
	})
	return &CompiledKeymap{entries: entries}
}

func (c *CompiledKeymap) Len() int {
	if c == nil {
		return 0
	}
	return len(c.entries)
}

func (c *CompiledKeymap) MatchWithPattern(e *tcell.EventKey) (string, string, bool) {
	if c == nil || e == nil {
		return "", "", false
	}
	for i := range c.entries {
		if c.entries[i].Spec.Matches(e) {
			return c.entries[i].Pattern, c.entries[i].Action, true
		}
	}
	return "", "", false
}

func (c *CompiledKeymap) Match(e *tcell.EventKey) string {
	_, action, ok := c.MatchWithPattern(e)
	if !ok {
		return ""
	}
	return action
}
