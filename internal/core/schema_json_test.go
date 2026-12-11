package core

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

type schemaObject = map[string]any

func componentJSONSchema(t *testing.T) []byte {
	t.Helper()
	common := SharedComponentProps()
	defs := schemaObject{
		"SharedProps": schemaObject{"properties": jsonProperties(t, ComponentSchema{}, common)},
		"Size": schemaObject{"anyOf": []any{
			schemaObject{"type": "number", "minimum": 0, "maximum": 1000000},
			schemaObject{"type": "string", "pattern": `^(auto|[0-9]+(\.[0-9]+)?%)$`},
		}},
		"BorderStyle":    schemaObject{"type": "string", "enum": []string{"single", "rounded", "double", "thick", "heavy", "ascii", "none", "true", "false"}},
		"CursorStyle":    schemaObject{"type": "string"},
		"UnderlineStyle": schemaObject{"type": "string"},
		"Value":          true,
	}
	for _, kind := range strings.Fields("Anchor BorderGlyphs BorderSides Choice ColumnSpec Document EditorSpan FileEntry Highlight Insets Key ListItem Span Style TableRow TreeItem") {
		defs[kind] = schemaObject{"type": "object"}
	}
	variants := make([]any, 0, len(componentSchemaList))
	for _, s := range ComponentSchemas() {
		if s.Type == "custom" || s.Type == SlotType {
			continue
		}
		local := slices.DeleteFunc(s.PropertyNames(), func(p string) bool { return slices.Contains(common, p) })
		props := schemaObject{
			"type": "object", "allOf": []any{schemaObject{"$ref": "#/$defs/SharedProps"}},
			"properties": jsonProperties(t, s, local), "unevaluatedProperties": false,
		}
		variants = append(variants, schemaObject{
			"title": s.Type, "description": s.Description,
			"properties": schemaObject{"type": schemaObject{"const": s.Type}, "props": props},
		})
	}
	root := schemaObject{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"title":   "LugoTUI component tree", "type": "object", "$defs": defs,
		"description": "Canonical JSON authoring shape. Runtime and Lua apply additional semantic checks. Go and Lua callbacks cannot be serialized.",
		"required":    []string{"type"}, "additionalProperties": false, "anyOf": variants,
		"properties": schemaObject{
			"type": schemaObject{"type": "string"}, "id": schemaObject{"type": "string", "maxLength": MaxIDBytes},
			"props":    schemaObject{"type": "object"},
			"children": schemaObject{"type": "array", "maxItems": MaxNodes, "items": schemaObject{"$ref": "#"}},
		},
	}
	assertSchemaRefs(t, defs, root)
	data, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(data, '\n')
}

func jsonProperties(t *testing.T, s ComponentSchema, names []string) schemaObject {
	t.Helper()
	props := make(schemaObject, len(names))
	for _, name := range names {
		p := s.Property(name)
		if strings.HasPrefix(p.Type, "fun(") {
			props[name] = false
			continue
		}
		shape := jsonShape(t, p.Type)
		shape["description"] = p.Description
		if p.Default != "" {
			shape["default"] = json.RawMessage(p.Default)
		}
		if p.Type == "string" && len(p.Enum) > 0 {
			shape["examples"] = p.Enum
		}
		props[name] = shape
	}
	return props
}

func jsonShape(t *testing.T, typ string) schemaObject {
	t.Helper()
	if alternatives := schemaAlternatives(typ); len(alternatives) > 1 {
		var enum []string
		for _, alt := range alternatives {
			if !strings.HasPrefix(alt, `"`) {
				break
			}
			enum = append(enum, strings.Trim(alt, `"`))
		}
		if len(enum) == len(alternatives) {
			return schemaObject{"type": "string", "enum": enum}
		}
		items := make([]any, 0, len(alternatives))
		for _, alt := range alternatives {
			items = append(items, jsonShape(t, alt))
		}
		return schemaObject{"anyOf": items}
	}
	if item, ok := strings.CutSuffix(typ, "[]"); ok {
		if strings.HasPrefix(item, "(") {
			item = item[1 : len(item)-1]
		}
		return schemaObject{"type": "array", "items": jsonShape(t, item)}
	}
	if name, ok := strings.CutPrefix(typ, "Lugo."); ok {
		return schemaObject{"$ref": "#/$defs/" + name}
	}
	if strings.HasPrefix(typ, `"`) {
		return schemaObject{"const": strings.Trim(typ, `"`)}
	}
	switch typ {
	case "string", "number", "integer", "boolean":
		return schemaObject{"type": typ}
	case "table<string, string>":
		return schemaObject{"type": "object", "additionalProperties": schemaObject{"type": "string"}}
	default:
		t.Fatalf("undocumented JSON mapping for %q", typ)
		return nil
	}
}

func schemaAlternatives(typ string) []string {
	var parts []string
	start, nesting := 0, 0
	for i, c := range typ {
		switch c {
		case '(', '<':
			nesting++
		case ')', '>':
			nesting--
		case '|':
			if nesting == 0 {
				parts = append(parts, typ[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, typ[start:])
}

func assertSchemaRefs(t *testing.T, defs schemaObject, value any) {
	t.Helper()
	switch v := value.(type) {
	case schemaObject:
		if ref, ok := v["$ref"].(string); ok && ref != "#" {
			if _, exists := defs[strings.TrimPrefix(ref, "#/$defs/")]; !exists {
				t.Fatalf("unresolved schema reference %q", ref)
			}
		}
		for _, field := range v {
			assertSchemaRefs(t, defs, field)
		}
	case []any:
		for _, item := range v {
			assertSchemaRefs(t, defs, item)
		}
	}
}
