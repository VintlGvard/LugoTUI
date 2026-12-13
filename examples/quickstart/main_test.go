package main

import (
	"testing"

	lugo "github.com/VintlGvard/LugoTUI"
	"github.com/VintlGvard/LugoTUI/tuitest"
)

func TestCounter(t *testing.T) {
	p := tuitest.New(t, tuitest.WithProgramOption(
		lugo.WithViewFunc(counter), lugo.WithState("count", 0),
	))
	p.AssertFocus("add")
	p.Press("enter")
	p.AssertContains("Count: 1")
}
