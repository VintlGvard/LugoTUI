package main

import (
	"log"

	lugo "github.com/VintlGvard/LugoTUI"
)

func counter(rt *lugo.Runtime) *lugo.Node {
	return lugo.Column(
		lugo.Textf("Count: %d", rt.Int("count")),
		lugo.Button("Add").SetID("add").AutoFocus().OnClickErr(func() error {
			return rt.AddInt("count", 1)
		}),
	)
}

func main() {
	if err := lugo.QuickViewFunc(counter, nil, lugo.WithState("count", 0)); err != nil {
		log.Fatal(err)
	}
}
