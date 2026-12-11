package main

import (
	"log"

	lugo "github.com/VintlGvard/LugoTUI"
)

const source = `
return {
  view=ui.column {
    padding=1, gap=1,
    ui.text {text="Lua layout, Go controls"},
    ui.text {bind="status"},
    ui.slot("editor", {width=32})
  }
}`

func main() {
	err := lugo.RunSource(source,
		lugo.WithState("status", "Ready"),
		lugo.WithSlot("editor", func(rt *lugo.Runtime) *lugo.Node {
			return lugo.Column(
				lugo.Input("name", "Type your name").SetID("name"),
				lugo.Button("Greet").SetID("greet").OnClickErr(func() error {
					return rt.Set("status", "Hello, "+rt.String("name")+"!")
				}),
			)
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
}
