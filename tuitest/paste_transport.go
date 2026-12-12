package tuitest

import "github.com/gdamore/tcell/v2"

type pilotScreen struct{ tcell.SimulationScreen }

type inputBatch struct {
	tcell.EventTime
	sendTo func(func(tcell.Event) bool) bool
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
		if batch, ok := event.(*inputBatch); ok {
			if !batch.sendTo(send) {
				return
			}
		} else if !send(event) {
			return
		}
	}
}

func sendText(text string, send func(tcell.Event) bool) bool {
	for _, r := range text {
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
	return true
}
