package input

import (
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/gdamore/tcell/v2"
)

func FuzzChordMatcher(f *testing.F) {
	f.Add("ctrl+x", "ctrl+x b\x00g g\x00leader w\x00ctrl+c\x00ctrl+c a", []byte{0, 1, 2, 3, 4, 5, 6, 7, 8})
	f.Add("", "f3 r\x00[ ]\x00ctrl+k [x] y\x00invalid [\x00\x00", []byte{10, 20, 30, 40, 255})
	f.Add("leader", "leader a\x00a b c\x00", []byte{1, 1, 1, 9, 2})

	tokenPool := []string{
		"ctrl+x", "ctrl+k", "ctrl+c", "ctrl+z", "alt+b", "shift+enter",
		"f3", "g", "w", "a", "b", "r", "x", "y", "[", "]", "[x]", "[ ]",
		"leader", "esc", "tab", "界", "invalid_token",
	}
	keyPool := []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyCtrlX, 0, tcell.ModCtrl),
		tcell.NewEventKey(tcell.KeyCtrlK, 0, tcell.ModCtrl),
		tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModCtrl),
		tcell.NewEventKey(tcell.KeyCtrlZ, 0, tcell.ModCtrl),
		tcell.NewEventKey(tcell.KeyRune, 'b', tcell.ModAlt),
		tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModShift),
		tcell.NewEventKey(tcell.KeyF3, 0, tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, 'w', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, 'b', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, '界', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone),
		tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone),
		nil,
	}

	f.Fuzz(func(t *testing.T, leader, rawMap string, seq []byte) {
		if len(leader) > 256 || len(rawMap) > 4096 || len(seq) > 256 {
			return
		}
		km := make(map[string]string)
		idx := 0
		for i := 0; i < len(rawMap) && len(km) < 24; {
			next := i
			for next < len(rawMap) && rawMap[next] != 0 {
				next++
			}
			pat := rawMap[i:next]
			i = next + 1
			if pat != "" {
				km[pat] = "act_" + string(rune('a'+(idx%26)))
				idx++
			}
		}
		for i := 0; i+1 < len(seq) && len(km) < 32; i += 2 {
			t1 := tokenPool[int(seq[i])%len(tokenPool)]
			t2 := tokenPool[int(seq[i+1])%len(tokenPool)]
			km[t1+" "+t2] = "pair_" + string(rune('a'+(i%26)))
		}

		clk := core.NewVirtualClock(time.Unix(1000, 0))
		st := &ChordState{
			Clock:   clk,
			Leader:  leader,
			Timeout: 500 * time.Millisecond,
		}
		ck := CompileKeymapStringWithLeader(km, leader)
		ckAny := CompileKeymapAnyWithLeader(map[string]any{
			"g g":      "top",
			"leader x": "lx",
			"bad":      123,
		}, leader)
		if ckAny != nil {
			_ = ckAny.Len()
			_ = ckAny.HasChords()
		}

		for i, b := range seq {
			if i >= 128 {
				break
			}
			switch b % 20 {
			case 18:
				clk.Advance(250 * time.Millisecond)
				st.Expire(clk.Now())
			case 19:
				clk.Advance(600 * time.Millisecond)
				if st.Active() && !st.Expire(clk.Now()) {
					t.Fatal("active chord did not expire after timeout")
				}
			default:
				ev := keyPool[int(b)%len(keyPool)]
				wasActive := st.Active()
				act, status := ck.MatchChord(st, ev)
				if ev == nil {
					if status != ChordNone || act != "" {
						t.Fatalf("nil event returned status=%v act=%q", status, act)
					}
					continue
				}
				if wasActive && ev.Key() == tcell.KeyEsc && ev.Modifiers() == tcell.ModNone {
					if status != ChordCancelled || st.Active() {
						t.Fatalf("Esc while active gave status=%v active=%v", status, st.Active())
					}
				}
				switch status {
				case ChordPending:
					if !st.Active() || st.Pending() == "" || st.Deadline().IsZero() || act != "" {
						t.Fatalf("invalid pending state: active=%v pending=%q deadline=%v act=%q", st.Active(), st.Pending(), st.Deadline(), act)
					}
				case ChordMatched, ChordCancelled, ChordMismatch:
					if st.Active() || st.Pending() != "" || !st.Deadline().IsZero() {
						t.Fatalf("terminal status %v left active state: pending=%q", status, st.Pending())
					}
					if status == ChordMatched && act == "" {
						t.Fatal("ChordMatched returned empty action")
					}
				case ChordNone:
					if st.Active() || act != "" {
						t.Fatalf("ChordNone left active=%v act=%q", st.Active(), act)
					}
				default:
					t.Fatalf("unexpected chord status %v", status)
				}
			}
		}
		st.Reset()
		if st.Active() || st.Pending() != "" || !st.Deadline().IsZero() {
			t.Fatal("Reset left non-empty chord state")
		}
	})
}
