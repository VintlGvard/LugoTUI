package core

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateSchemaReference = flag.Bool("update-schema-reference", false, "regenerate docs/component-schema.md")

func TestComponentSchemaReference(t *testing.T) {
	var out bytes.Buffer
	out.WriteString("# Component schema catalog\n\n")
	out.WriteString("Generated from `internal/core/schema.go`. Lists component-specific metadata, not an allowlist; common and legacy properties are described in [Widgets](widgets.md). `custom` is Go-only.\n\n")
	out.WriteString("| Type | Category | Focusable by default | Requires ID | Properties | Events |\n")
	out.WriteString("| --- | --- | --- | --- | --- | --- |\n")
	for _, s := range ComponentSchemas() {
		fmt.Fprintf(&out, "| `%s` | %s | %t | %t | %s | %s |\n",
			s.Type, s.Category, s.Focusable, s.RequiresID, strings.Join(s.Props, ", "), strings.Join(s.Events, ", "))
	}
	path := filepath.Join("..", "..", "docs", "component-schema.md")
	if *updateSchemaReference {
		if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	actual, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, out.Bytes()) {
		t.Fatal("regenerate: go test ./internal/core -run '^TestComponentSchemaReference$' -update-schema-reference")
	}
}
