package core

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var updateSchemaReference = flag.Bool("update-schema-reference", false, "regenerate docs/component-schema.md")

func TestComponentSchemaReference(t *testing.T) {
	first := componentSchemaMarkdown()
	if !bytes.Equal(first, componentSchemaMarkdown()) {
		t.Fatal("component reference is not deterministic")
	}
	checkSchemaArtifact(t, "component-schema.md", first)
	first = componentJSONSchema(t)
	if !bytes.Equal(first, componentJSONSchema(t)) {
		t.Fatal("component JSON Schema is not deterministic")
	}
	checkSchemaArtifact(t, "component-schema.json", first)
}

func componentSchemaMarkdown() []byte {
	var out bytes.Buffer
	out.WriteString("# Component schema catalog\n\n")
	out.WriteString("Generated from `internal/core`. See also [JSON Schema](component-schema.json), [LuaLS](lugotui.d.lua), and [Widgets](widgets.md). Lua-specific types in the catalog may have a narrower JSON representation or no JSON representation. Legacy property combinations and runtime cross-field checks are not fully described by JSON Schema.\n\n")
	out.WriteString("| Type | Category | Focusable by default | Requires ID | Description |\n")
	out.WriteString("| --- | --- | --- | --- | --- |\n")
	for _, s := range ComponentSchemas() {
		fmt.Fprintf(&out, "| [`%s`](#%s) | %s | %t | %t | %s |\n", s.Type, s.Type, s.Category, s.Focusable, s.RequiresID, s.Description)
	}
	common := SharedComponentProps()
	out.WriteString("\n## Shared properties\n\n")
	writePropertyTable(&out, ComponentSchema{}, common)
	for _, s := range ComponentSchemas() {
		fmt.Fprintf(&out, "\n## %s\n\n", s.Type)
		props := s.PropertyNames()
		if s.Type != SlotType {
			props = slices.DeleteFunc(props, func(p string) bool { return slices.Contains(common, p) })
		}
		if len(props) == 0 {
			out.WriteString("Only shared properties.\n")
			continue
		}
		writePropertyTable(&out, s, props)
	}
	out.WriteString("\n## Composite constructors\n\nConstructors expand into canonical nodes; raw tree and IPC schemas use those node types.\n\n")
	out.WriteString("| Go | Lua | Root node | Constructor fields |\n| --- | --- | --- | --- |\n")
	for _, s := range CompositeSchemas() {
		fmt.Fprintf(&out, "| `%s` | `ui.%s` | `%s` | %s |\n", s.Go, s.Lua, s.Root, s.Fields)
	}
	return out.Bytes()
}

func writePropertyTable(out *bytes.Buffer, s ComponentSchema, props []string) {
	out.WriteString("| Property | Type | Default | Description |\n| --- | --- | --- | --- |\n")
	for _, name := range props {
		p := s.Property(name)
		kind := strings.ReplaceAll(p.Type, "|", `\|`)
		def := "—"
		if p.Default != "" {
			def = "`" + p.Default + "`"
		}
		fmt.Fprintf(out, "| `%s` | `%s` | %s | %s |\n", name, kind, def, p.Description)
	}
}

func checkSchemaArtifact(t *testing.T, name string, data []byte) {
	t.Helper()
	path := filepath.Join("..", "..", "docs", name)
	if *updateSchemaReference {
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	actual, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, data) {
		t.Fatalf("%s drifted; regenerate: go test ./internal/core -run '^TestComponentSchemaReference$' -update-schema-reference", name)
	}
}
