package core

import (
	"slices"
	"strings"
)

type PropertySchema struct {
	Type        string
	Enum        []string
	StrictEnum  bool
	Default     string
	Description string
}

var sharedComponentProps = strings.Fields(`
	align_self anchor auto_focus basis bg bold border border_bg border_bottom border_color border_fg
	border_glyphs border_left border_right border_sides border_style border_top bottom direction disabled
	dim fg focusable grow height hidden hover_bg hover_fg italic layer left margin margin_bottom
	margin_horizontal margin_left margin_right margin_top margin_vertical margin_x margin_y max_height
	max_width min_height min_width nav nav_down nav_left nav_right nav_up on_blur on_focus on_hover
	on_leave on_mouse padding padding_bottom padding_horizontal padding_left padding_right padding_top
	padding_vertical padding_x padding_y portal position reverse right shrink strikethrough style top
	underline underline_color underline_style url width z_index
`)

func SharedComponentProps() []string { return slices.Clone(sharedComponentProps) }

var propertyTypes = func() map[string]string {
	types := make(map[string]string)
	for _, row := range []struct{ kind, names string }{
		{"string", `active active_dot bg bind border_bg border_color border_fg char close_char current_dir cursor_char
			echo_character empty empty_text error_text fg field_error fill hover_fg hover_bg inactive_dot label language
			nav_up nav_down nav_left nav_right open_char percent_format placeholder prefix prompt query reset_key
			separator source suffix text title title_fg underline_color url validation_error validation_pattern value wrap`},
		{"boolean", `always_filter animated auto_focus auto_height bold border_bottom border_left border_right border_top
			checked close_on_backdrop close_on_esc collapse_context command_palette copy_on_select dialog_cancel dim dir_allowed
			disabled file_allowed filterable flex_wrap focusable form_summary full guard_activation hidden italic line_numbers
			loading modal multi_select overflow_x portal required reverse running selectable show_header show_help show_hidden
			show_icons show_line_numbers show_pagination show_percentage show_permissions show_size show_status show_suggestions
			show_title soft_wrap sort_desc sortable spatial_nav sticky_bottom strikethrough submit_on_enter subsecond underline`},
		{"integer", `arm_delay blink_speed branch_indent char_limit count cursor_blink_speed delay duration estimate_height
			interval item_height item_version min_size overscan page page_size per_page scroll_x selected sort_column
			split_size total ttl`},
		{"number", `gap grow margin_top margin_right margin_bottom margin_left margin_x margin_y margin_horizontal margin_vertical
			padding_top padding_right padding_bottom padding_left padding_x padding_y padding_horizontal padding_vertical
			percent ratio shrink z_index`},
		{"Lugo.Size", "width height basis min_width max_width min_height max_height top right bottom left"},
		{"number|number[]|Lugo.Insets", "padding margin"},
		{"string[]", "allowed_extensions frames labels"},
		{"Lugo.Size[]", "grid_columns grid_rows"},
		{"number[]", "values highlight_lines"},
		{"Lugo.Anchor", "anchor"},
		{"Lugo.Style|string", "style"},
		{"Lugo.BorderStyle|boolean|Lugo.BorderSides", "border"},
		{"Lugo.BorderStyle", "border_style"},
		{"Lugo.BorderSides", "border_sides"},
		{"Lugo.BorderGlyphs", "border_glyphs"},
		{"Lugo.CursorStyle", "cursor_style"},
		{"Lugo.UnderlineStyle", "underline_style"},
		{"Lugo.ColumnSpec[]", "columns"},
		{"(string[]|Lugo.TableRow)[]", "rows"},
		{"(string|Lugo.Choice)[]", "options"},
		{"Lugo.EditorSpan[]", "editor_spans"},
		{"Lugo.Span[]", "spans"},
		{"Lugo.Highlight[]", "highlights"},
		{"string[]", "suggestions"},
		{"Lugo.Document", "document"},
		{"Lugo.Key[]", "keys"},
		{"table<string, string>", "keymap nav"},
		{"string[]", "gradient"},
		{"fun(index: integer, width: integer, item: Lugo.Value): Lugo.Node", "render_item"},
	} {
		for _, name := range strings.Fields(row.names) {
			types[name] = row.kind
		}
	}
	return types
}()

var propertyEnums = map[string][]string{
	"align":        {"start", "center", "end", "stretch"},
	"axis":         {"horizontal", "vertical"},
	"backdrop":     {"none", "dim", "fill"},
	"button_style": {"plain", "filled", "chevrons", "parens"},
	"cursor_mode":  {"blink", "static", "hidden", "hide"},
	"diff_mode":    {"auto", "unified", "side_by_side"},
	"direction":    {"row", "column"},
	"echo":         {"normal", "password", "none"},
	"form_action":  {"submit", "cancel"},
	"format":       {"clock", "duration", "compact"},
	"justify":      {"start", "center", "end", "space-between", "space-around"},
	"layer":        {string(LayerBase), string(LayerPopup), string(LayerDialog), string(LayerToast), string(LayerCritical)},
	"position":     {"relative", "absolute"},
	"severity":     {"neutral", "info", "success", "warn", "error"},
	"wrap":         {"none", "char", "word"},
}

func (s ComponentSchema) Property(name string) PropertySchema {
	prop := describePropertyType(s.Type, name)
	prop.Description = propertyDescriptions[name]
	if strings.HasPrefix(name, "on_") {
		prop.Description = "Action dispatched on " + strings.ReplaceAll(strings.TrimPrefix(name, "on_"), "_", " ") + "."
	}
	return prop
}

func (s ComponentSchema) PropertyNames() []string {
	props := append(slices.Clone(s.Props), s.Events...)
	if s.Type != SlotType {
		props = append(props, sharedComponentProps...)
	}
	slices.Sort(props)
	return slices.Compact(props)
}

func ComponentProperty(component, name string) PropertySchema {
	return (ComponentSchema{Type: component}).Property(name)
}

func describePropertyType(component, name string) PropertySchema {
	if strings.HasPrefix(name, "on_") {
		return PropertySchema{Type: "string"}
	}
	property := name
	if name == "align_self" {
		property = "align"
	}
	if values := propertyEnums[property]; len(values) != 0 {
		kind := LuaLiterals(values...)
		if name == "backdrop" {
			kind = "string"
		}
		return PropertySchema{Type: kind, Enum: slices.Clone(values), StrictEnum: strictPropertyEnum(property), Default: propertyDefaults[name]}
	}
	switch name {
	case "show_scrollbar":
		return PropertySchema{Type: `boolean|"auto"`, Enum: []string{"auto"}, Default: "false"}
	case "items":
		return PropertySchema{Type: componentItemTypes[component]}
	case "mode":
		if component == "paginator" {
			return PropertySchema{Type: LuaLiterals("numeric", "dots"), Enum: []string{"numeric", "dots"}, Default: `"numeric"`}
		}
		values := propertyEnums["cursor_mode"]
		return PropertySchema{Type: LuaLiterals(values...), Enum: slices.Clone(values), Default: `"blink"`}
	case "preset":
		return PropertySchema{Type: "string"}
	default:
		return PropertySchema{Type: propertyTypes[name], Default: propertyDefaults[name]}
	}
}

func strictPropertyEnum(name string) bool {
	switch name {
	case "align", "axis", "diff_mode", "direction", "form_action", "justify", "position", "severity":
		return true
	default:
		return false
	}
}

func validPropertyEnum(name string, v any) bool {
	value, ok := v.(string)
	return ok && slices.Contains(propertyEnums[name], value)
}

var componentItemTypes = map[string]string{
	"list": "(string|Lugo.ListItem)[]", "tree": "(string|Lugo.TreeItem)[]",
	"filepicker": "(string|Lugo.FileEntry)[]", "virtual_list": "Lugo.Value[]",
}

var propertyDefaults = map[string]string{
	"grow": "0", "position": `"relative"`, "disabled": "false", "hidden": "false", "flex_wrap": "false",
	"sticky_bottom": "false", "copy_on_select": "false", "overflow_x": "false", "auto_height": "false",
	"cursor_mode": `"blink"`, "soft_wrap": "false", "collapse_context": "false",
}

func LuaLiterals(values ...string) string {
	return `"` + strings.Join(values, `"|"`) + `"`
}
