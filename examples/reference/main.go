package main

import (
	"embed"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	lugo "github.com/VintlGvard/LugoTUI"
)

//go:embed app.lua chrome.lua
var scene embed.FS

func main() {
	hybrid := flag.Bool("hybrid", false, "render the shell in Lua and mount the Go workspace")
	check := flag.Bool("check", false, "validate without a terminal")
	devTools := flag.Bool("dev-tools", false, "enable the F12 inspector")
	child := flag.Bool("terminal-child", false, "print the fixed terminal check message and exit")
	flag.Parse()
	if *child {
		if _, err := fmt.Fprintln(os.Stdout, "Harbor Log: terminal handed off to the local child."); err != nil {
			log.Fatal(err)
		}
		return
	}
	var opts []lugo.Option
	if *check {
		opts = append(opts, lugo.WithCheck())
	}
	if *devTools {
		opts = append(opts, lugo.WithDevTools())
	}
	if err := newHarborProgram(*hybrid, terminalProbe, opts...).Run(); err != nil {
		log.Fatal(err)
	}
}

func terminalProbe() (*exec.Cmd, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("find Harbor Log executable: %w", err)
	}
	return exec.Command(exe, "-terminal-child"), nil
}

func newHarborProgram(hybrid bool, command func() (*exec.Cmd, error), extra ...lugo.Option) *lugo.Program {
	var program *lugo.Program
	opts := []lugo.Option{
		lugo.WithTheme(harborTheme),
		lugo.WithTitle("Harbor Log | Pier 07"),
		lugo.WithMouse(true), lugo.WithPaste(true),
		lugo.WithReservedKeys(lugo.AppReservedKeys()),
		lugo.WithLeader("F3", time.Second), lugo.WithKeyBindings(harborKeys...),
		lugo.WithInitialData(map[string]any{"revision_kind": "diff", "status": "Enter logs a note | Ctrl+J new line | Ctrl+Q quit"}),
		lugo.WithHandlers(harborActions(func() *lugo.Program { return program }, command)),
	}
	if hybrid {
		opts = append(opts, lugo.WithAppFile("app.lua"), lugo.WithLuaFS(scene), lugo.WithSlot("workspace", func(*lugo.Runtime) *lugo.Node {
			return workspace()
		}))
	} else {
		opts = append(opts, lugo.WithView(goFrame()))
	}
	program = lugo.NewProgram(append(opts, extra...)...)
	return program
}
