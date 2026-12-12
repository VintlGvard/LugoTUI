package main

import (
	"testing"
	"time"

	lugo "github.com/VintlGvard/LugoTUI"
	"github.com/VintlGvard/LugoTUI/tuitest"
)

func TestAIChatStreamAndReset(t *testing.T) {
	p := tuitest.New(t, tuitest.WithSize(100, 28), tuitest.WithProgramFactory(func(harness ...lugo.Option) *lugo.Program {
		program, err := newChatProgram(harness...)
		if err != nil {
			t.Fatal(err)
		}
		return program
	}))
	p.AssertFocus("draft")
	p.AssertContains("LUGOTUI AI CHAT")
	p.AssertContains("MarkdownStream")

	p.Press("Enter")
	p.AssertContains("Enter a prompt first")

	p.Paste("Show me ipc")
	p.Press("Ctrl+J")
	p.Paste("please")
	p.Press("Enter")
	p.AssertContains("You: Show me ipc")
	p.AssertContains("Streaming local response")

	for range 10 {
		p.Advance(100 * time.Millisecond)
	}
	p.AssertContains("Local Agent IPC")
	p.AssertContains("snapshot")
	p.AssertContains("Ready")

	p.Press("Ctrl+L")
	p.AssertContains("Transcript cleared")
	p.AssertNotContains("Local Agent IPC")
}
