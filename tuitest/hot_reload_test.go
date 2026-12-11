package tuitest

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func writeReloadFile(t *testing.T, dir, path, source string) string {
	t.Helper()
	name := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return name
}

func TestHotReloadWatchesNestedModulesAndRecovers(t *testing.T) {
	dir := t.TempDir()
	const entry = `return {view=ui.text{id='output', text=require('view.header')}}`
	writeReloadFile(t, dir, "app.lua", entry)
	writeReloadFile(t, dir, "view/header.lua", `return require('view.label')`)
	leaf := writeReloadFile(t, dir, "view/label.lua", `return 'old label'`)
	const interval = 25 * time.Millisecond
	p := New(t, WithAppFile("app.lua"), WithProgramOption(tui.WithLuaRoot(dir), tui.WithHotReloadInterval(interval)))
	p.AssertContains("old label")

	writeReloadFile(t, dir, "view/label.lua", `return 'intermediate label'`)
	p.Advance(interval)
	p.AssertContains("old label")
	writeReloadFile(t, dir, "view/label.lua", `return 'newest label'`)
	p.Advance(interval)
	p.AssertContains("old label")
	p.Advance(interval)
	p.AssertContains("newest label")
	p.AssertNotContains("intermediate label")

	if err := os.Remove(leaf); err != nil {
		t.Fatal(err)
	}
	p.Advance(interval)
	p.Advance(interval)
	p.AssertContains("newest label")
	p.AssertContains("view.label")
	writeReloadFile(t, dir, "view/label.lua", `return require('replacement')`)
	p.Advance(interval)
	p.Advance(interval)
	p.AssertContains("replacement")
	draws := p.DrawCount()
	for range 8 {
		p.Advance(interval)
	}
	if p.DrawCount() != draws {
		t.Fatal("an unchanged failure triggered another reload")
	}

	writeReloadFile(t, dir, "replacement.lua", `return 'recovered label'`)
	p.Advance(interval)
	p.Advance(interval)
	p.AssertContains("recovered label")
	p.AssertNotContains("require")
	writeReloadFile(t, dir, "app.lua", `return {view=ui.text{text='no modules'}}`)
	p.Advance(interval)
	p.Advance(interval)
	p.AssertContains("no modules")
	draws = p.DrawCount()
	writeReloadFile(t, dir, "replacement.lua", `return 'unused module'`)
	for range 6 {
		p.Advance(interval)
	}
	if p.DrawCount() != draws {
		t.Fatal("a dependency from a retired graph triggered a reload")
	}
	p.Close()
	if count := p.Clock().PendingCount(); count != 0 {
		t.Fatalf("watcher left %d timers after shutdown", count)
	}
}

func TestHotReloadSameMetadataAndDisabledWatcher(t *testing.T) {
	for _, interval := range []time.Duration{time.Millisecond, 0} {
		name := "digest"
		if interval == 0 {
			name = "disabled"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeReloadFile(t, dir, "app.lua", `return {view=ui.text{text=require('label')}}`)
			label := writeReloadFile(t, dir, "label.lua", `return 'aaa'`)
			stamp := time.Unix(1700000000, 0)
			if err := os.Chtimes(label, stamp, stamp); err != nil {
				t.Fatal(err)
			}
			p := New(t, WithAppFile("app.lua"), WithProgramOption(tui.WithLuaRoot(dir), tui.WithHotReloadInterval(interval)))
			p.AssertContains("aaa")
			writeReloadFile(t, dir, "label.lua", `return 'bbb'`)
			if err := os.Chtimes(label, stamp, stamp); err != nil {
				t.Fatal(err)
			}
			for range 8 {
				p.Advance(time.Millisecond)
			}
			if interval != 0 {
				p.AssertContains("bbb")
				return
			}
			p.AssertContains("aaa")
			if count := p.Clock().PendingCount(); count != 0 {
				t.Fatalf("disabled watcher scheduled %d timers", count)
			}
			if err := p.Program().Reload(); err != nil {
				t.Fatal(err)
			}
			p.Drain()
			p.AssertContains("bbb")
		})
	}
}

func TestHotReloadWithLuaFSIsOptIn(t *testing.T) {
	for _, watch := range []bool{false, true} {
		name := "default"
		if watch {
			name = "enabled"
		}
		t.Run(name, func(t *testing.T) {
			fsys := fstest.MapFS{
				"label.lua": {Data: []byte(`return 'first'`)},
			}
			opts := []tui.Option{tui.WithLuaFS(fsys)}
			if watch {
				opts = append(opts, tui.WithHotReloadInterval(time.Millisecond))
			}
			p := New(t, WithSource(`return {view=ui.text{text=require('label')}}`), WithProgramOption(opts...))
			p.AssertContains("first")
			fsys["label.lua"] = &fstest.MapFile{Data: []byte(`return 'second version'`)}
			for range 6 {
				p.Advance(time.Millisecond)
			}
			if watch {
				p.AssertContains("second version")
				return
			}
			p.AssertContains("first")
			if count := p.Clock().PendingCount(); count != 0 {
				t.Fatalf("default fs.FS watcher scheduled %d timers", count)
			}
		})
	}
}
