package tuitest

import (
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
)

func (p *Pilot) Press(keys ...string) {
	p.t.Helper()
	var batch []tcell.Event
	for _, entry := range keys {
		tokens := strings.Fields(entry)
		if len(tokens) == 0 && entry != "" {
			tokens = []string{entry}
		}
		for _, tok := range tokens {
			if strings.EqualFold(tok, "leader") {
				if p.leaderKey == "" {
					p.t.Fatalf("tuitest: Press(%q) requires WithLeader", entry)
				}
				for _, ltok := range strings.Fields(p.leaderKey) {
					batch = append(batch, p.parseKeyEvent(ltok, entry))
				}
				continue
			}
			batch = append(batch, p.parseKeyEvent(tok, entry))
		}
	}
	p.sendBatch(func(send func(tcell.Event) bool) bool {
		for _, key := range batch {
			if !send(key) {
				return false
			}
		}
		return true
	})
}

func (p *Pilot) parseKeyEvent(tok, raw string) *tcell.EventKey {
	p.t.Helper()
	var mod tcell.ModMask
	rest := tok
	for {
		m, next, ok := stripTestModifier(rest)
		if !ok {
			break
		}
		mod |= m
		rest = next
	}
	if rest == "" {
		p.t.Fatalf("tuitest: invalid key pattern %q", raw)
	}
	lower := strings.ToLower(rest)
	switch lower {
	case "enter", "return":
		return tcell.NewEventKey(tcell.KeyEnter, 0, mod)
	case "esc", "escape":
		return tcell.NewEventKey(tcell.KeyEscape, 0, mod)
	case "tab":
		return tcell.NewEventKey(tcell.KeyTab, 0, mod)
	case "backtab":
		return tcell.NewEventKey(tcell.KeyBacktab, 0, mod)
	case "backspace", "bs":
		return tcell.NewEventKey(tcell.KeyBackspace2, 0, mod)
	case "delete", "del":
		return tcell.NewEventKey(tcell.KeyDelete, 0, mod)
	case "insert", "ins":
		return tcell.NewEventKey(tcell.KeyInsert, 0, mod)
	case "up":
		return tcell.NewEventKey(tcell.KeyUp, 0, mod)
	case "down":
		return tcell.NewEventKey(tcell.KeyDown, 0, mod)
	case "left":
		return tcell.NewEventKey(tcell.KeyLeft, 0, mod)
	case "right":
		return tcell.NewEventKey(tcell.KeyRight, 0, mod)
	case "home":
		return tcell.NewEventKey(tcell.KeyHome, 0, mod)
	case "end":
		return tcell.NewEventKey(tcell.KeyEnd, 0, mod)
	case "pgup", "pageup":
		return tcell.NewEventKey(tcell.KeyPgUp, 0, mod)
	case "pgdown", "pgdn", "pagedown":
		return tcell.NewEventKey(tcell.KeyPgDn, 0, mod)
	case "space":
		if mod&tcell.ModCtrl != 0 {
			return tcell.NewEventKey(tcell.KeyCtrlSpace, 0, mod)
		}
		return tcell.NewEventKey(tcell.KeyRune, ' ', mod)
	}
	if strings.HasPrefix(lower, "f") && len(lower) > 1 {
		if num, err := strconv.Atoi(lower[1:]); err == nil && num >= 1 && num <= 64 {
			return tcell.NewEventKey(tcell.KeyF1+tcell.Key(num-1), 0, mod)
		}
	}
	if len(rest) >= 7 && strings.EqualFold(rest[:5], "rune[") && rest[len(rest)-1] == ']' {
		inner := rest[5 : len(rest)-1]
		r, sz := utf8.DecodeRuneInString(inner)
		if r == utf8.RuneError || sz != len(inner) {
			p.t.Fatalf("tuitest: invalid key pattern %q", raw)
		}
		return tcell.NewEventKey(tcell.KeyRune, r, mod)
	}
	r, sz := utf8.DecodeRuneInString(rest)
	if r == utf8.RuneError || sz != len(rest) {
		p.t.Fatalf("tuitest: unknown key %q in %q", tok, raw)
	}
	if mod&tcell.ModCtrl != 0 {
		lr := unicode.ToLower(r)
		if lr >= 'a' && lr <= 'z' {
			return tcell.NewEventKey(tcell.KeyCtrlA+tcell.Key(lr-'a'), 0, mod)
		}
	}
	return tcell.NewEventKey(tcell.KeyRune, r, mod)
}

func stripTestModifier(s string) (tcell.ModMask, string, bool) {
	prefixes := []struct {
		prefix string
		mod    tcell.ModMask
	}{
		{"ctrl+", tcell.ModCtrl},
		{"ctrl-", tcell.ModCtrl},
		{"c-", tcell.ModCtrl},
		{"alt+", tcell.ModAlt},
		{"alt-", tcell.ModAlt},
		{"a-", tcell.ModAlt},
		{"meta+", tcell.ModMeta},
		{"meta-", tcell.ModMeta},
		{"m-", tcell.ModMeta},
		{"super+", tcell.ModMeta},
		{"super-", tcell.ModMeta},
		{"hyper+", tcell.ModHyper},
		{"hyper-", tcell.ModHyper},
		{"shift+", tcell.ModShift},
		{"shift-", tcell.ModShift},
		{"s-", tcell.ModShift},
	}
	for _, item := range prefixes {
		if len(s) > len(item.prefix) && strings.EqualFold(s[:len(item.prefix)], item.prefix) {
			return item.mod, s[len(item.prefix):], true
		}
	}
	return 0, s, false
}

func (p *Pilot) Type(text string) {
	p.t.Helper()
	p.sendBatch(func(send func(tcell.Event) bool) bool {
		return sendText(text, send)
	})
}

func (p *Pilot) Paste(text string) {
	p.t.Helper()
	p.sendBatch(func(send func(tcell.Event) bool) bool {
		return send(tcell.NewEventPaste(true)) && sendText(text, send) && send(tcell.NewEventPaste(false))
	})
}

func (p *Pilot) sendBatch(sendTo func(func(tcell.Event) bool) bool) {
	p.t.Helper()
	select {
	case <-p.program.Done():
		return
	default:
	}
	if err := p.sim.PostEvent(&inputBatch{sendTo: sendTo}); err != nil {
		p.t.Fatalf("tuitest: enqueue input: %v", err)
	}
	p.Drain()
}

func (p *Pilot) centerOf(id string) (int, int) {
	p.t.Helper()
	p.snapshotMu.RLock()
	ns, ok := p.snapshot.nodes[id]
	p.snapshotMu.RUnlock()
	if !ok {
		p.t.Fatalf("tuitest: node %q not found in rendered frame", id)
	}
	if !ns.visible || ns.clip.W <= 0 || ns.clip.H <= 0 {
		p.t.Fatalf("tuitest: node %q is hidden or has empty clip %+v", id, ns.clip)
	}
	return ns.clip.X + ns.clip.W/2, ns.clip.Y + ns.clip.H/2
}

func (p *Pilot) Click(id string) {
	p.t.Helper()
	x, y := p.centerOf(id)
	p.ClickAt(x, y)
}

func (p *Pilot) ClickAt(x, y int) {
	p.t.Helper()
	_ = p.sim.PostEvent(tcell.NewEventMouse(x, y, tcell.ButtonPrimary, tcell.ModNone))
	_ = p.sim.PostEvent(tcell.NewEventMouse(x, y, tcell.ButtonNone, tcell.ModNone))
	p.Drain()
}

func (p *Pilot) Drag(x1, y1, x2, y2 int) {
	p.t.Helper()
	_ = p.sim.PostEvent(tcell.NewEventMouse(x1, y1, tcell.ButtonPrimary, tcell.ModNone))
	_ = p.sim.PostEvent(tcell.NewEventMouse(x2, y2, tcell.ButtonPrimary, tcell.ModNone))
	_ = p.sim.PostEvent(tcell.NewEventMouse(x2, y2, tcell.ButtonNone, tcell.ModNone))
	p.Drain()
}

func (p *Pilot) Hover(id string) {
	p.t.Helper()
	x, y := p.centerOf(id)
	p.HoverAt(x, y)
}

func (p *Pilot) HoverAt(x, y int) {
	p.t.Helper()
	_ = p.sim.PostEvent(tcell.NewEventMouse(x, y, tcell.ButtonNone, tcell.ModNone))
	p.Drain()
}

func (p *Pilot) Scroll(id string, delta int) {
	p.t.Helper()
	x, y := p.centerOf(id)
	p.ScrollAt(x, y, delta)
}

func (p *Pilot) ScrollAt(x, y, delta int) {
	p.t.Helper()
	if delta == 0 {
		return
	}
	btn := tcell.WheelDown
	steps := delta
	if delta < 0 {
		btn = tcell.WheelUp
		steps = -delta
	}
	p.sendBatch(func(send func(tcell.Event) bool) bool {
		for range steps {
			if !send(tcell.NewEventMouse(x, y, btn, tcell.ModNone)) {
				return false
			}
		}
		return true
	})
}

func (p *Pilot) Resize(w, h int) {
	p.t.Helper()
	p.sim.SetSize(w, h)
	_ = p.sim.PostEvent(tcell.NewEventResize(w, h))
	p.Drain()
}

func (p *Pilot) FocusWindow(focused bool) {
	p.t.Helper()
	_ = p.sim.PostEvent(tcell.NewEventFocus(focused))
	p.Drain()
}

func (p *Pilot) Advance(d time.Duration) {
	p.t.Helper()
	if d <= 0 {
		p.Drain()
		return
	}
	target := p.clock.Now().Add(d)
	for {
		dl, ok := p.clock.NextOneShotDeadline()
		if !ok || dl.After(target) {
			break
		}
		step := dl.Sub(p.clock.Now())
		p.clock.Advance(step)
		p.Drain()
	}
	if rem := target.Sub(p.clock.Now()); rem > 0 {
		p.clock.Advance(rem)
	}
	p.Drain()
}
