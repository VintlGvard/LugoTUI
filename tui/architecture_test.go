package tui

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestArchitectureDependencies(t *testing.T) {
	const modulePrefix = "github.com/VintlGvard/LugoTUI/"
	internalRoot := filepath.Join("..", "internal")
	fset := token.NewFileSet()

	type rule struct {
		pkg           string
		stdlibOnly    bool
		forbiddenSub  []string
		forbiddenPkgs []string
	}
	rules := map[string]rule{
		"internal/core":                {pkg: "internal/core", stdlibOnly: true},
		"internal/protocol":            {pkg: "internal/protocol", forbiddenPkgs: []string{"github.com/yuin/gopher-lua", "github.com/gdamore/tcell/v2", modulePrefix + "internal/runtime", modulePrefix + "internal/runner", modulePrefix + "internal/script/lua"}},
		"internal/state":               {pkg: "internal/state", forbiddenPkgs: []string{"github.com/yuin/gopher-lua", modulePrefix + "internal/runtime", modulePrefix + "internal/runner"}},
		"internal/terminal":            {pkg: "internal/terminal", forbiddenPkgs: []string{"github.com/yuin/gopher-lua", modulePrefix + "internal/runtime", modulePrefix + "internal/runner"}},
		"internal/text":                {pkg: "internal/text", forbiddenPkgs: []string{"github.com/yuin/gopher-lua", modulePrefix + "internal/runtime", modulePrefix + "internal/runner"}},
		"internal/scheduler":           {pkg: "internal/scheduler", forbiddenPkgs: []string{"github.com/yuin/gopher-lua", "github.com/gdamore/tcell/v2", modulePrefix + "internal/runtime", modulePrefix + "internal/runner"}},
		"internal/transport":           {pkg: "internal/transport", forbiddenPkgs: []string{"github.com/yuin/gopher-lua", "github.com/gdamore/tcell/v2", modulePrefix + "internal/runtime", modulePrefix + "internal/runner"}},
		"internal/layout":              {pkg: "internal/layout", forbiddenPkgs: []string{"github.com/yuin/gopher-lua", modulePrefix + "internal/runtime", modulePrefix + "internal/runner"}},
		"internal/render":              {pkg: "internal/render", forbiddenPkgs: []string{"github.com/yuin/gopher-lua", modulePrefix + "internal/runtime", modulePrefix + "internal/runner"}},
		"internal/input":               {pkg: "internal/input", forbiddenPkgs: []string{"github.com/yuin/gopher-lua", modulePrefix + "internal/runtime", modulePrefix + "internal/runner"}},
		"internal/widgets":             {pkg: "internal/widgets", forbiddenPkgs: []string{"github.com/yuin/gopher-lua", modulePrefix + "internal/runtime", modulePrefix + "internal/runner"}},
		"internal/widgets/primitives":  {pkg: "internal/widgets/primitives", forbiddenPkgs: []string{"github.com/yuin/gopher-lua", modulePrefix + "internal/runtime", modulePrefix + "internal/runner"}},
		"internal/widgets/collections": {pkg: "internal/widgets/collections", forbiddenPkgs: []string{"github.com/yuin/gopher-lua", modulePrefix + "internal/runtime", modulePrefix + "internal/runner"}},
		"internal/widgets/editors":     {pkg: "internal/widgets/editors", forbiddenPkgs: []string{"github.com/yuin/gopher-lua", modulePrefix + "internal/runtime", modulePrefix + "internal/runner"}},
		"internal/script/lua":          {pkg: "internal/script/lua", forbiddenPkgs: []string{modulePrefix + "internal/runtime", modulePrefix + "internal/runner"}},
		"internal/runtime":             {pkg: "internal/runtime", forbiddenPkgs: []string{modulePrefix + "internal/runner"}},
	}

	err := filepath.WalkDir(internalRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return err
		}
		rel, err := filepath.Rel(filepath.Join(".."), filepath.Dir(path))
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		r, ok := rules[rel]
		if !ok {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range file.Imports {
			importPath := strings.Trim(imp.Path.Value, `"`)
			if r.stdlibOnly && strings.Contains(importPath, ".") {
				t.Errorf("%s imports non-stdlib package %q", path, importPath)
			}
			for _, bad := range r.forbiddenPkgs {
				if importPath == bad {
					t.Errorf("%s imports forbidden package %q", path, importPath)
				}
			}
			for _, sub := range r.forbiddenSub {
				if strings.Contains(importPath, sub) {
					t.Errorf("%s imports forbidden package %q", path, importPath)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
