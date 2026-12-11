package tuitest

import "github.com/gdamore/tcell/v2"

type pilotScreen struct{ tcell.SimulationScreen }

type pasteBatch struct {
	tcell.EventTime
	text string
}

func (s pilotScreen) ChannelEvents(out chan<- tcell.Event, quit <-chan struct{}) {
	defer close(out)
	events := make(chan tcell.Event)
	go s.SimulationScreen.ChannelEvents(events, quit)
	send := func(event tcell.Event) bool {
		select {
		case <-quit:
			return false
		case out <- event:
			return true
		}
	}
	for event := range events {
		if paste, ok := event.(*pasteBatch); ok {
			if !paste.sendTo(send) {
				return
			}
		} else if !send(event) {
			return
		}
	}
}

func (p *pasteBatch) sendTo(send func(tcell.Event) bool) bool {
	if !send(tcell.NewEventPaste(true)) {
		return false
	}
	for _, r := range p.text {
		key := tcell.KeyRune
		switch r {
		case '\n':
			key, r = tcell.KeyEnter, 0
		case '\t':
			key, r = tcell.KeyTab, 0
		}
		if !send(tcell.NewEventKey(key, r, tcell.ModNone)) {
			return false
		}
	}
	return send(tcell.NewEventPaste(false))
}
