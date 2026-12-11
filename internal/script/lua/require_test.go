package lua

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func TestSandboxedRequire(t *testing.T) {
	calls := map[string]int{}
	files := map[string]string{
		"components/header.lua": `return {label = require("label")}`,
		"label.lua":             `return "ready"`,
		"once.lua":              `return false`,
		"empty.lua":             ``,
	}
	script, err := LoadScript(`
		local header = require("components.header")
		assert(require("components.header") == header)
		assert(require("once") == false and require("once") == false)
		assert(require("empty") == true)
		assert(require("ui") == ui and package == nil and io == nil and os == nil and module == nil)
		return { view = ui.text{text = header.label}, actions = {
			check = function() assert(require("components.header") == header) end,
			late = function() require("late") end
		} }
	`, "app.lua", Host{}, func(_ context.Context, path string, _ int) (string, error) {
		calls[path]++
		src, ok := files[path]
		if !ok {
			return "", errors.New("unexpected read")
		}
		return src, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer script.L.Close()
	if err := CallAction(script.L, script.Actions, "check", nil); err != nil {
		t.Fatal(err)
	}
	if err := CallAction(script.L, script.Actions, "late", nil); err == nil || !strings.Contains(err.Error(), "initialization") {
		t.Fatalf("late require: %v", err)
	}
	if len(calls) != 4 {
		t.Fatalf("filesystem reads: %v", calls)
	}
	for path, count := range calls {
		if count != 1 {
			t.Fatalf("%s read %d times", path, count)
		}
	}
}

func TestSandboxedRequireLimits(t *testing.T) {
	for _, tc := range []struct {
		name, source, want string
		read               ModuleReader
	}{
		{"cycle", `pcall(require, "a"); return {view=ui.text{}}`, "cyclic", moduleFixture(`return require("b")`, `return require("a")`)},
		{"depth", `require("m0")`, "depth", func(_ context.Context, path string, _ int) (string, error) {
			var n int
			if _, err := fmt.Sscanf(path, "m%d.lua", &n); err != nil {
				return "", err
			}
			return fmt.Sprintf(`return require("m%d")`, n+1), nil
		}},
		{"count", `for i=1,1000 do require("m"..i) end`, "module count", moduleFixture("", "")},
		{"bytes", `require("a"); require("b")`, "1 MiB", moduleFixture("--"+strings.Repeat("x", core.MaxText/2-2), "--"+strings.Repeat("x", core.MaxText/2-2))},
		{"time", `require("a")`, "deadline", moduleFixture(`while true do end`, "")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			script, err := LoadScript(tc.source, "app.lua", Host{}, tc.read)
			if script != nil {
				script.L.Close()
				t.Fatal("invalid script loaded")
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

func moduleFixture(a, b string) ModuleReader {
	return func(_ context.Context, path string, _ int) (string, error) {
		if path == "a.lua" {
			return a, nil
		}
		return b, nil
	}
}

func FuzzModulePath(f *testing.F) {
	for _, name := range []string{"components.header", "../outside", "/tmp/file", `C:\temp`, "a..b", "a\x00b", "a．b", "a.%2e"} {
		f.Add(name)
	}
	f.Fuzz(func(t *testing.T, name string) {
		file, ok := modulePath(name)
		if !ok {
			return
		}
		if len(name) > 128 || file != strings.ReplaceAll(name, ".", "/")+".lua" {
			t.Fatalf("unsafe mapping %q -> %q", name, file)
		}
		for _, part := range strings.Split(strings.TrimSuffix(file, ".lua"), "/") {
			if part == "" || strings.ContainsAny(part, ".\\:\x00%") {
				t.Fatalf("unsafe component %q from %q", part, name)
			}
		}
	})
}
