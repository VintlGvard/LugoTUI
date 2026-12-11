package main

import (
	"flag"
	"fmt"
	"log"

	lugo "github.com/VintlGvard/LugoTUI"
)

var sceneTheme = lugo.Theme{Foreground: "#d8dee9", Background: "#101820"}

func editor(rt *lugo.Runtime) *lugo.Node {
	return lugo.Column(
		lugo.Input("draft", "Type a draft").SetID("editor").AutoFocus(),
		lugo.Button("Save").SetID("save").OnClickErr(func() error {
			return rt.Set("saved", rt.String("draft"))
		}),
	)
}

func goScene(rt *lugo.Runtime) *lugo.Node {
	width, _ := rt.ViewportSize()
	title := rt.Memo(fmt.Sprintf("heading.%d", width), func() *lugo.Node {
		return lugo.Textf("Draft at %d cells", width).SetID("heading").
			Style(lugo.NewStyle().FG("#88c0d0").Bold(true))
	})
	status := "Ready"
	if value, ok := rt.Model("saved").(string); ok {
		status = "Saved: " + value
	}
	return lugo.Column(title,
		lugo.Text(status).SetID("status"),
		lugo.Box(editor(rt)).SetID("slot.editor"),
	).SetID("app").Padding(1).Gap(1)
}

func main() {
	native := flag.Bool("go", false, "run the equivalent Pure Go view")
	check := flag.Bool("check", false, "validate without a terminal")
	root := flag.String("root", "examples/reactive/scene", "directory for the Lua scene")
	flag.Parse()
	options := []lugo.Option{lugo.WithTheme(sceneTheme)}
	if *check {
		options = append(options, lugo.WithCheck())
	}
	var err error
	if *native {
		err = lugo.QuickViewFunc(goScene, nil, options...)
	} else {
		err = lugo.RunApp("app.lua", append(options, lugo.WithLuaRoot(*root), lugo.WithSlot("editor", editor))...)
	}
	if err != nil {
		log.Fatal(err)
	}
}
