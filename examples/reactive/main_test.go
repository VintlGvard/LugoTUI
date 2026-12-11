package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	lugo "github.com/VintlGvard/LugoTUI"
	"github.com/VintlGvard/LugoTUI/tuitest"
)

func TestReactiveExampleGoLuaGolden(t *testing.T) {
	dir := filepath.Join("..", "..", "tuitest", "testdata")
	for _, mode := range []struct {
		name string
		opts []tuitest.Option
	}{
		{"go", []tuitest.Option{tuitest.WithViewFunc(goScene)}},
		{"lua", []tuitest.Option{tuitest.WithAppFile("app.lua"), tuitest.WithProgramOption(lugo.WithLuaRoot("scene"), lugo.WithSlot("editor", editor))}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			p := tuitest.New(t, append(mode.opts, tuitest.WithSize(40, 10), tuitest.WithTheme(sceneTheme))...)
			p.AssertFocus("editor")
			p.Type("café 界")
			p.Press("Tab")
			p.Press("Enter")
			p.AssertContains("Saved: café 界")
			p.Resize(21, 8)
			p.AssertContains("Draft at 21 cells")
			p.Resize(40, 10)
			p.AssertFocus("save")
			p.AssertGoldenWithOptions("w6_reactive", tuitest.GoldenOptions{Dir: dir, Styled: true})
		})
	}
}

func TestReactiveExampleAppearanceHotReload(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"app.lua", "appearance.lua"} {
		data, err := os.ReadFile(filepath.Join("scene", name))
		if err != nil {
			t.Fatal(err)
		}
		writeSceneFile(t, root, name, string(data))
	}
	const interval = 25 * time.Millisecond
	p := tuitest.New(t, tuitest.WithAppFile("app.lua"), tuitest.WithSize(100, 12),
		tuitest.WithTheme(lugo.Theme{Foreground: "red"}),
		tuitest.WithProgramOption(lugo.WithLuaRoot(root), lugo.WithSlot("editor", editor), lugo.WithHotReloadInterval(interval)))
	p.Type("界")
	before := p.StyledText()
	if !strings.Contains(before, "#88c0d0") || !strings.Contains(before, "#101820") {
		t.Fatalf("declared appearance did not override the Go base theme:\n%s", before)
	}
	writeSceneFile(t, root, "appearance.lua", `return {theme={foreground="red"}, styles={other={bold=true}}}`)
	p.Advance(interval)
	p.Advance(interval)
	p.AssertContains(`unknown style "card"`)
	p.AssertFocus("editor")
	p.AssertContains("界")
	if !strings.Contains(p.StyledText(), "#88c0d0") {
		t.Fatal("invalid reload replaced a committed style")
	}
	writeSceneFile(t, root, "appearance.lua", `return {theme={background="#223344"}, styles={card={fg="#aabbcc",bold=true}}}`)
	p.Advance(interval)
	p.Advance(interval)
	p.AssertNotContains("unknown style")
	p.AssertContains("界")
	p.AssertFocus("editor")
	changed := p.StyledText()
	if strings.Contains(changed, "fg=#88c0d0,bg=#223344,a=B") || !strings.Contains(changed, "fg=#aabbcc,bg=#223344,a=B") {
		t.Fatalf("appearance did not change atomically:\n%s", changed)
	}
	p.Press("Tab")
	p.Press("Enter")
	p.AssertContains("Saved: 界")
}

func writeSceneFile(t *testing.T, root, name, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}
