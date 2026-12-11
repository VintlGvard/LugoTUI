package lua

import (
	"bytes"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	glua "github.com/yuin/gopher-lua"
)

var updateLuaLS = flag.Bool("update-luals", false, "regenerate docs/lugotui.d.lua")

func TestLuaLSReference(t *testing.T) {
	first := luaLSReference(t)
	if !bytes.Equal(first, luaLSReference(t)) {
		t.Fatal("LuaLS output is not deterministic")
	}
	path := filepath.Join("..", "..", "..", "docs", "lugotui.d.lua")
	if *updateLuaLS {
		if err := os.WriteFile(path, first, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(first, got) {
		t.Fatalf("regenerate: go test ./internal/script/lua -run '^TestLuaLSReference$' -update-luals (%v)", err)
	}
}

func luaLSReference(t *testing.T) []byte {
	t.Helper()
	var out bytes.Buffer
	out.WriteString(luaLSValueTypes)
	out.WriteString("\n---@class Lugo.Theme\n")
	fields := core.ThemeFields()
	for _, field := range slices.Sorted(maps.Keys(fields)) {
		kind := fields[field]
		if kind == "float64" {
			kind = "number"
		}
		fmt.Fprintf(&out, "---@field %s? %s\n", field, kind)
	}
	out.WriteString("\n---@class Lugo.Node\n---@field id? string\n---@field type? string\n---@field children? Lugo.Node[]\n---@field [integer] Lugo.Node\n")
	common := core.SharedComponentProps()
	for _, field := range common {
		writeLuaLSProperty(t, &out, "", field)
	}
	out.WriteByte('\n')
	api := maps.Clone(luaHelperSignatures)
	for _, schema := range core.ComponentSchemas() {
		if schema.Type == "custom" {
			continue
		}
		name := "Lugo." + schema.Type
		if schema.Type == core.SlotType {
			fmt.Fprintf(&out, "---@class %s\n", name)
			api[schema.Type] = "fun(name: string, layout?: " + name + "): Lugo.Node"
		} else {
			fmt.Fprintf(&out, "---@class %s: Lugo.Node\n", name)
			api[schema.Type] = "fun(props: " + name + "): " + name
		}
		props := append(slices.Clone(schema.Props), schema.Events...)
		slices.Sort(props)
		for _, field := range slices.Compact(props) {
			if schema.Type == core.SlotType || !slices.Contains(common, field) {
				writeLuaLSProperty(t, &out, schema.Type, field)
			}
		}
		out.WriteByte('\n')
	}
	for _, schema := range core.CompositeSchemas() {
		fmt.Fprintf(&out, "---@class Lugo.%s: Lugo.%s\n", schema.Lua, schema.Root)
		for _, prop := range luaCompositionFields[schema.Lua] {
			fmt.Fprintln(&out, "---@field "+prop)
		}
		out.WriteByte('\n')
		api[schema.Lua] = "fun(props: Lugo." + schema.Lua + "): Lugo." + schema.Root
	}
	assertLuaAPI(t, api)
	out.WriteString("---@class Lugo.UI\n")
	for _, name := range slices.Sorted(maps.Keys(api)) {
		fmt.Fprintf(&out, "---@field %s %s\n", name, api[name])
	}
	out.WriteString("local ui = {}\n\n---@class Lugo.Host\n---@field dispatch fun(action: string, payload?: Lugo.Value, options?: boolean|Lugo.DispatchOptions)\nhost = {}\n\nreturn ui\n")
	return out.Bytes()
}

func writeLuaLSProperty(t *testing.T, out *bytes.Buffer, component, name string) {
	t.Helper()
	prop := core.ComponentProperty(component, name)
	if prop.Type == "" {
		t.Fatalf("component %q property %q has no type metadata", component, name)
	}
	fmt.Fprintf(out, "---@field %s? %s # %s", name, prop.Type, prop.Description)
	if prop.Default != "" {
		fmt.Fprintf(out, " Default: %s.", prop.Default)
	}
	out.WriteByte('\n')
}

func assertLuaAPI(t *testing.T, api map[string]string) {
	t.Helper()
	script, err := LoadScript(`return {view = ui.text{}}`, "<schema>", Host{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer script.L.Close()
	table := script.L.GetGlobal("ui").(*glua.LTable)
	var actual []string
	table.ForEach(func(name, value glua.LValue) {
		if value.Type() != glua.LTFunction {
			t.Errorf("ui.%s is not a function", name)
		}
		actual = append(actual, name.String())
	})
	slices.Sort(actual)
	expected := slices.Sorted(maps.Keys(api))
	if !slices.Equal(actual, expected) {
		t.Fatalf("Lua signature drift\nregistered: %s\n  declared: %s", strings.Join(actual, " "), strings.Join(expected, " "))
	}
}

var luaCompositionFields = map[string][]string{
	"dialog":          {"body? Lugo.Node", "actions? Lugo.Node[]"},
	"confirm_dialog":  {"text? string", "on_confirm? string", "on_cancel? string"},
	"command_palette": {"keys? Lugo.Key[]"},
}

var luaHelperSignatures = map[string]string{
	"apply_form_validation": `fun(id: string, ticket: string, messages: table<string, string>): boolean`,
	"begin_form_validation": `fun(id: string): string`,
	"breakpoint":            `fun(): "xs"|"sm"|"md"|"lg"|"xl"`,
	"clipboard_get":         `fun(): string`,
	"clipboard_set":         `fun(text: string)`,
	"code_block":            `fun(props: Lugo.viewport): Lugo.viewport`,
	"diff_view":             `fun(props: Lugo.viewport): Lugo.viewport`,
	"editor_spans":          `fun(id: string): Lugo.EditorSpan[]`,
	"enter_alt_screen":      `fun()`,
	"exit_alt_screen":       `fun()`,
	"focus":                 `fun(id: string)`,
	"focus_direction":       `fun(direction: "up"|"down"|"left"|"right"): string?`,
	"focus_next":            `fun(): string?`,
	"focus_prev":            `fun(): string?`,
	"focused":               `fun(): string?`,
	"get":                   `fun(key: string): Lugo.Value`,
	"is_at_bottom":          `fun(id: string): boolean`,
	"key":                   `fun(binding: Lugo.Key): Lugo.Key`,
	"markdown_stream":       `fun(source?: string): Lugo.MarkdownStream`,
	"memo":                  `fun(key: string, build: fun(): Lugo.Node): Lugo.Node`,
	"parse_ansi":            `fun(source: string): Lugo.Document`,
	"parse_markdown":        `fun(source: string, options?: integer|Lugo.MarkdownOptions): Lugo.Document`,
	"patch":                 `fun(id_or_changes: string|table<string, Lugo.Patch>, props?: Lugo.Patch)`,
	"patch_all":             `fun(changes: table<string, Lugo.Patch>)`,
	"pending_chord":         `fun(): string`,
	"plain_text":            `fun(document: Lugo.Document): string`,
	"replace":               `fun(id: string, subtree: Lugo.Node)`,
	"scoped_id":             `fun(scope: string, key: string): string`,
	"scroll_to":             `fun(id: string, x_or_y: integer, y?: integer)`,
	"scroll_to_bottom":      `fun(id: string)`,
	"scroll_to_index":       `fun(id: string, index: integer)`,
	"set":                   `fun(key: string, value: Lugo.Value)`,
	"styled_document":       `fun(lines: Lugo.Line[]): Lugo.Document`,
	"textinput":             `fun(props: Lugo.input): Lugo.input`,
	"viewport_size":         `fun(): integer, integer`,
}
