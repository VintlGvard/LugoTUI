package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/runtime"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func BenchmarkLuaHotReload(b *testing.B) {
	for _, moduleCount := range []int{0, 2, 16} {
		b.Run(fmt.Sprintf("modules-%d", moduleCount), func(b *testing.B) {
			dir := b.TempDir()
			source := "local label = 'idle'\n"
			for i := range moduleCount {
				name := fmt.Sprintf("piece%d", i)
				source += fmt.Sprintf("label = require(%q)\n", name)
				data := "return 'idle'\n--" + strings.Repeat("x", 4<<10)
				if err := os.WriteFile(filepath.Join(dir, name+".lua"), []byte(data), 0600); err != nil {
					b.Fatal(err)
				}
			}
			source += `return {view=ui.column{ui.text{text=label}, ui.slot('native')}}`
			if err := os.WriteFile(filepath.Join(dir, "app.lua"), []byte(source), 0600); err != nil {
				b.Fatal(err)
			}
			options := Options{AppFile: "app.lua", LuaRoot: &dir}
			env, err := openLuaEnvironment(options)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(func() {
				if err := env.close(); err != nil {
					b.Error(err)
				}
			})
			initial := newLuaSourceBatch(options, env)
			entry, err := initial.entry(options)
			if err != nil {
				b.Fatal(err)
			}
			current, err := runtime.LoadWithModules(entry, options.AppFile, nil, nil, false,
				map[string]func(*runtime.Runtime) *widgets.Node{"native": func(*runtime.Runtime) *widgets.Node { return widgets.Text("slot") }},
				initial.modules())
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(func() { current.Close() })
			watcher := &luaWatcher{env: env}
			watcher.record(initial.files, true)
			b.Run("candidate", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					batch := newLuaSourceBatch(options, env)
					source, err := batch.entry(options)
					if err != nil {
						b.Fatal(err)
					}
					next, err := current.ReloadWithModules(source, "", batch.modules())
					if err != nil {
						b.Fatal(err)
					}
					if err := batch.verify(); err != nil {
						next.Close()
						b.Fatal(err)
					}
					watcher.record(batch.files, true)
					current.Close()
					current = next
				}
			})
			b.Run("idle-poll", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if watcher.poll() {
						b.Fatal("unchanged source scheduled a reload")
					}
				}
			})
		})
	}
}
