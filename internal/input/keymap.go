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

type CompiledChord struct {
	Pattern string
	Steps   []terminal.KeySpec
	Action  string
}

type CompiledKeymap struct {
	entries []CompiledEntry
	chords  []CompiledChord
}

func CompileKeymapString(km map[string]string) *CompiledKeymap {
	return CompileKeymapStringWithLeader(km, "")
}

func CompileKeymapStringWithLeader(km map[string]string, leader string) *CompiledKeymap {
	if len(km) == 0 {
		return nil
	}
	entries := make([]CompiledEntry, 0, len(km))
	var chords []CompiledChord
	for pattern, action := range km {
		if pattern == "" || action == "" {
			continue
		}
		steps, ok := parseChordSteps(pattern, leader)
		if !ok {
			if leader == "" {
				entries = append(entries, CompiledEntry{
					Pattern: pattern,
					Spec:    terminal.ParseKeySpec(pattern),
					Action:  action,
				})
			}
			continue
		}
		if len(steps) == 1 {
			entries = append(entries, CompiledEntry{
				Pattern: pattern,
				Spec:    steps[0],
				Action:  action,
			})
		} else {
			chords = append(chords, CompiledChord{
				Pattern: pattern,
				Steps:   steps,
				Action:  action,
			})
		}
	}
	return finalizeCompiledKeymap(entries, chords)
}

func CompileKeymapAny(km map[string]any) *CompiledKeymap {
	return CompileKeymapAnyWithLeader(km, "")
}

func CompileKeymapAnyWithLeader(km map[string]any, leader string) *CompiledKeymap {
	if len(km) == 0 {
		return nil
	}
	entries := make([]CompiledEntry, 0, len(km))
	var chords []CompiledChord
	for pattern, raw := range km {
		action, ok := raw.(string)
		if !ok || pattern == "" || action == "" {
			continue
		}
		steps, ok := parseChordSteps(pattern, leader)
		if !ok {
			if leader == "" {
				entries = append(entries, CompiledEntry{
					Pattern: pattern,
					Spec:    terminal.ParseKeySpec(pattern),
					Action:  action,
				})
			}
			continue
		}
		if len(steps) == 1 {
			entries = append(entries, CompiledEntry{
				Pattern: pattern,
				Spec:    steps[0],
				Action:  action,
			})
		} else {
			chords = append(chords, CompiledChord{
				Pattern: pattern,
				Steps:   steps,
				Action:  action,
			})
		}
	}
	return finalizeCompiledKeymap(entries, chords)
}

func finalizeCompiledKeymap(entries []CompiledEntry, chords []CompiledChord) *CompiledKeymap {
	if len(entries) == 0 && len(chords) == 0 {
		return nil
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Pattern < entries[j].Pattern
	})
	sort.Slice(chords, func(i, j int) bool {
		return chords[i].Pattern < chords[j].Pattern
	})
	return &CompiledKeymap{entries: entries, chords: chords}
}

func (c *CompiledKeymap) Len() int {
	if c == nil {
		return 0
	}
	return len(c.entries) + len(c.chords)
}

func (c *CompiledKeymap) HasChords() bool {
	return c != nil && len(c.chords) > 0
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

func chordStepLabel(spec terminal.KeySpec) string {
	if tok := spec.Canonical(); tok != "" {
		return tok
	}
	return spec.Raw()
}

func (c *CompiledKeymap) MatchChord(st *ChordState, e *tcell.EventKey) (string, ChordStatus) {
	if e == nil {
		return "", ChordNone
	}
	now := st.now()
	if st != nil {
		st.Expire(now)
	}
	if st != nil && st.Active() {
		if e.Key() == tcell.KeyEsc && e.Modifiers() == tcell.ModNone {
			st.Reset()
			return "", ChordCancelled
		}
		if c == nil || len(c.chords) == 0 {
			st.Reset()
			return "", ChordMismatch
		}
		idx := len(st.history)
		hasPrefix := false
		prefixToken := ""
		for i := range c.chords {
			ch := &c.chords[i]
			if len(ch.Steps) <= idx {
				continue
			}
			matchedPrefix := true
			for k := 0; k < idx; k++ {
				if !ch.Steps[k].Matches(st.history[k]) {
					matchedPrefix = false
					break
				}
			}
			if !matchedPrefix || !ch.Steps[idx].Matches(e) {
				continue
			}
			if len(ch.Steps) == idx+1 {
				st.Reset()
				return ch.Action, ChordMatched
			}
			if !hasPrefix {
				hasPrefix = true
				prefixToken = chordStepLabel(ch.Steps[idx])
			}
		}
		if hasPrefix {
			st.history = append(st.history, e)
			st.tokens = append(st.tokens, prefixToken)
			st.deadline = now.Add(st.effectiveTimeout())
			return "", ChordPending
		}
		st.Reset()
		return "", ChordMismatch
	}
	if act := c.Match(e); act != "" {
		return act, ChordMatched
	}
	if st == nil || c == nil || len(c.chords) == 0 {
		return "", ChordNone
	}
	for i := range c.chords {
		if c.chords[i].Steps[0].Matches(e) {
			st.history = append(st.history[:0], e)
			st.tokens = append(st.tokens[:0], chordStepLabel(c.chords[i].Steps[0]))
			st.deadline = now.Add(st.effectiveTimeout())
			return "", ChordPending
		}
	}
	return "", ChordNone
}
