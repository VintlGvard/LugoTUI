package main

import (
	"log"

	lugo "github.com/VintlGvard/LugoTUI"
	"github.com/VintlGvard/LugoTUI/examples/orbit/scene"
)

func main() {
	err := lugo.RunApp("examples/orbit/relay.lua",
		lugo.WithSlot("planet", func(*lugo.Runtime) *lugo.Node {
			return lugo.Custom(func(c lugo.Canvas) { scene.Planet(c) }).Grow(1)
		}),
		lugo.WithSlot("signal", func(rt *lugo.Runtime) *lugo.Node {
			return lugo.Custom(func(c lugo.Canvas) { scene.Signal(c, rt.String("draft")) }).Grow(1)
		}),
		lugo.WithSlot("log", func(*lugo.Runtime) *lugo.Node {
			input := lugo.Input("draft", "Type a flight note").SetID("draft").AutoFocus()
			return lugo.Panel(" Flight log ", input).Padding(0).Height(3)
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
}
