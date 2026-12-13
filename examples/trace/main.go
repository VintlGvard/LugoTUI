package main

import (
	"log"

	lugo "github.com/VintlGvard/LugoTUI"
)

func note(*lugo.Runtime) *lugo.Node {
	return lugo.Input("draft", "Add a note").SetID("draft").AutoFocus()
}

func main() {
	if err := lugo.RunApp("examples/trace/trace.lua", lugo.WithSlot("note", note)); err != nil {
		log.Fatal(err)
	}
}
