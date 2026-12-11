package core

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

func ValidateSidesProp(v any, key string) error {
	checkNum := func(x any) error {
		if f, ok := FloatVal(x); !ok || !Finite(f) || f < 0 || f > 1e6 {
			return fmt.Errorf("invalid %s", key)
		}
		return nil
	}
	switch x := v.(type) {
	case Sides:
		if x.Top < 0 || x.Right < 0 || x.Bottom < 0 || x.Left < 0 || x.Top > 1e6 || x.Right > 1e6 || x.Bottom > 1e6 || x.Left > 1e6 {
			return fmt.Errorf("invalid %s", key)
		}
		return nil
	case map[string]any:
		for k, val := range x {
			switch k {
			case "top", "right", "bottom", "left", "x", "y", "horizontal", "vertical":
				if err := checkNum(val); err != nil {
					return err
				}
			default:
				return fmt.Errorf("invalid %s key", key)
			}
		}
		return nil
	case []int:
		if len(x) == 0 || len(x) > 4 {
			return fmt.Errorf("invalid %s", key)
		}
		for _, val := range x {
			if err := checkNum(val); err != nil {
				return err
			}
		}
		return nil
	case []float64:
		if len(x) == 0 || len(x) > 4 {
			return fmt.Errorf("invalid %s", key)
		}
		for _, val := range x {
			if err := checkNum(val); err != nil {
				return err
			}
		}
		return nil
	case []any:
		if len(x) == 0 || len(x) > 4 {
			return fmt.Errorf("invalid %s", key)
		}
		for _, val := range x {
			if err := checkNum(val); err != nil {
				return err
			}
		}
		return nil
	default:
		return checkNum(v)
	}
}

func ValidateBorderMap(m map[string]any) error {
	for dir, val := range m {
		switch dir {
		case "top", "right", "bottom", "left":
			if _, ok := val.(bool); !ok {
				return fmt.Errorf("border.%s must be boolean", dir)
			}
		default:
			return errors.New("invalid border side")
		}
	}
	return nil
}

type ComponentSchema struct {
	Type        string
	Category    string
	Description string
	Focusable   bool
	RequiresID  bool
	Events      []string
	Props       []string
}

var componentSchemaList = []ComponentSchema{
	{Type: "badge", Category: "primitive", Props: []string{"text", "severity"}},
	{Type: "bar_chart", Category: "primitive", Props: []string{"values", "labels", "empty_text"}},
	{Type: "box", Category: "container", Events: []string{"on_close", "on_backdrop_click"}, Props: []string{"border", "border_sides", "border_style", "border_fg", "border_bg", "border_color", "padding", "margin", "modal", "close_on_esc", "on_close", "backdrop", "close_on_backdrop", "on_backdrop_click", "guard_activation", "arm_delay", "layer", "portal", "focusable", "keymap", "on_key", "flex_wrap"}},
	{Type: "button", Category: "primitive", Focusable: true, RequiresID: true, Events: []string{"on_click", "on_key"}, Props: []string{"text", "bind", "button_style", "prefix", "suffix", "on_click", "keymap", "on_key", "form_action", "dialog_cancel"}},
	{Type: "checkbox", Category: "primitive", Focusable: true, RequiresID: true, Events: []string{"on_change"}, Props: []string{"label", "bind", "checked", "on_change", "required"}},
	{Type: "column", Category: "container", Props: []string{"gap", "align", "justify", "padding", "margin", "keymap", "on_key", "flex_wrap"}},
	{Type: "cursor", Category: "primitive", Focusable: true, RequiresID: true, Props: []string{"mode", "char", "blink_speed", "cursor_style"}},
	{Type: "custom", Category: "primitive", Props: []string{"focusable", "keymap", "on_key"}},
	{Type: "divider", Category: "primitive", Props: []string{"axis", "title"}},
	{Type: "filepicker", Category: "collection", Focusable: true, RequiresID: true, Events: []string{"on_select", "on_change", "on_navigate"}, Props: []string{"items", "source", "current_dir", "allowed_extensions", "show_hidden", "file_allowed", "dir_allowed", "show_size", "show_permissions", "selected", "on_select", "on_change", "on_navigate"}},
	{Type: "form", Category: "container", RequiresID: true, Events: []string{"on_submit", "on_cancel"}, Props: []string{"gap", "padding", "on_submit", "on_cancel"}},
	{Type: "grid", Category: "container", Props: []string{"grid_columns", "grid_rows", "gap", "align", "padding", "margin", "keymap", "on_key"}},
	{Type: "help", Category: "primitive", Focusable: true, RequiresID: true, Props: []string{"keys", "full", "separator"}},
	{Type: "input", Category: "editor", Focusable: true, RequiresID: true, Events: []string{"on_change", "on_submit", "on_key"}, Props: []string{"text", "bind", "placeholder", "prompt", "wrap", "auto_height", "echo", "echo_character", "char_limit", "editor_spans", "suggestions", "show_suggestions", "validation_pattern", "validation_error", "cursor_mode", "cursor_blink_speed", "cursor_char", "cursor_style", "on_change", "on_submit", "required"}},
	{Type: "list", Category: "collection", Focusable: true, RequiresID: true, Events: []string{"on_select", "on_change", "on_highlight"}, Props: []string{"items", "source", "selected", "item_height", "filterable", "always_filter", "query", "loading", "empty_text", "error_text", "show_title", "show_status", "show_help", "show_pagination", "page_size", "title", "on_select", "on_change", "on_highlight", "command_palette", "keys"}},
	{Type: "overlay", Category: "container", Events: []string{"on_close", "on_backdrop_click"}, Props: []string{"padding", "margin", "modal", "close_on_esc", "on_close", "backdrop", "close_on_backdrop", "on_backdrop_click", "guard_activation", "arm_delay", "layer", "portal", "keymap", "on_key"}},
	{Type: "paginator", Category: "primitive", Focusable: true, RequiresID: true, Events: []string{"on_change"}, Props: []string{"page", "per_page", "total", "mode", "active_dot", "inactive_dot", "on_change"}},
	{Type: "panel", Category: "container", Events: []string{"on_close", "on_backdrop_click"}, Props: []string{"title", "title_fg", "border", "border_sides", "border_style", "border_fg", "border_bg", "border_color", "padding", "margin", "modal", "close_on_esc", "on_close", "backdrop", "close_on_backdrop", "on_backdrop_click", "guard_activation", "arm_delay", "layer", "portal", "keymap", "on_key"}},
	{Type: "progress", Category: "primitive", RequiresID: true, Props: []string{"percent", "animated", "duration", "gradient", "show_percentage", "percent_format", "fill", "empty"}},
	{Type: "radio_group", Category: "primitive", Focusable: true, RequiresID: true, Events: []string{"on_change"}, Props: []string{"axis", "bind", "options", "value", "on_change", "required"}},
	{Type: "row", Category: "container", Props: []string{"gap", "align", "justify", "padding", "margin", "keymap", "on_key", "flex_wrap"}},
	{Type: "scroll", Category: "container", Focusable: true, RequiresID: true, Props: []string{"gap", "align", "justify", "padding", "margin", "spatial_nav", "keymap", "on_key", "sticky_bottom", "show_scrollbar", "overflow_x", "scroll_x"}},
	{Type: "select", Category: "composite", Focusable: true, RequiresID: true, Events: []string{"on_change"}, Props: []string{"bind", "options", "value", "placeholder", "filterable", "on_change", "required"}},
	{Type: SlotType, Category: "container", RequiresID: true, Props: slotLayoutProps},
	{Type: "sparkline", Category: "primitive", Props: []string{"values", "empty_text"}},
	{Type: "spinner", Category: "primitive", RequiresID: true, Props: []string{"frames", "preset", "interval", "running"}},
	{Type: "split", Category: "container", Focusable: true, RequiresID: true, Props: []string{"axis", "ratio", "split_size", "min_size"}},
	{Type: "stopwatch", Category: "primitive", Focusable: true, RequiresID: true, Events: []string{"on_change"}, Props: []string{"running", "interval", "subsecond", "format", "reset_key", "on_change"}},
	{Type: "switch", Category: "primitive", Focusable: true, RequiresID: true, Events: []string{"on_change"}, Props: []string{"label", "bind", "checked", "on_change", "required"}},
	{Type: "tabs", Category: "container", Focusable: true, RequiresID: true, Events: []string{"on_change"}, Props: []string{"axis", "active", "bind", "on_change"}},
	{Type: "table", Category: "collection", Focusable: true, RequiresID: true, Events: []string{"on_select", "on_change"}, Props: []string{"columns", "rows", "source", "show_header", "selected", "spatial_nav", "sortable", "sort_column", "sort_desc", "multi_select", "empty_text", "on_select", "on_change"}},
	{Type: "text", Category: "primitive", Props: []string{"text", "bind", "spans", "wrap", "selectable", "copy_on_select", "style", "bold", "dim", "italic", "underline", "underline_style", "underline_color", "strikethrough", "reverse", "url", "fg", "bg", "field_error", "form_summary"}},
	{Type: "textarea", Category: "editor", Focusable: true, RequiresID: true, Events: []string{"on_change", "on_submit", "on_key"}, Props: []string{"text", "bind", "placeholder", "prompt", "wrap", "char_limit", "editor_spans", "line_numbers", "auto_height", "submit_on_enter", "cursor_mode", "cursor_blink_speed", "cursor_char", "cursor_style", "validation_pattern", "validation_error", "on_change", "on_submit", "required"}},
	{Type: "timer", Category: "primitive", Focusable: true, RequiresID: true, Events: []string{"on_timeout", "on_change"}, Props: []string{"duration", "running", "interval", "subsecond", "format", "reset_key", "on_timeout", "on_change"}},
	{Type: "toast", Category: "primitive", RequiresID: true, Props: []string{"text", "severity", "ttl"}},
	{Type: "toast_host", Category: "container", Props: []string{"width", "height", "right", "bottom", "gap"}},
	{Type: "tooltip", Category: "primitive", RequiresID: true, Props: []string{"text", "anchor", "delay", "ttl", "wrap"}},
	{Type: "tree", Category: "collection", Focusable: true, RequiresID: true, Events: []string{"on_select", "on_change", "on_expand"}, Props: []string{"items", "source", "selected", "branch_indent", "open_char", "close_char", "show_icons", "filterable", "query", "empty_text", "spatial_nav", "on_select", "on_change", "on_expand"}},
	{Type: "viewport", Category: "collection", Focusable: true, RequiresID: true, Events: []string{"on_change"}, Props: []string{"text", "bind", "document", "language", "diff_mode", "collapse_context", "soft_wrap", "show_line_numbers", "highlights", "highlight_lines", "sticky_bottom", "show_scrollbar", "scroll_x", "selectable", "copy_on_select", "spatial_nav", "on_change"}},
	{Type: "virtual_list", Category: "collection", Focusable: true, RequiresID: true, Events: []string{"on_select", "on_change"}, Props: []string{"count", "items", "source", "render_item", "item_height", "estimate_height", "overscan", "item_version", "selected", "sticky_bottom", "show_scrollbar", "empty_text", "on_select", "on_change"}},
}

var componentSchemaMap = func() map[string]ComponentSchema {
	m := make(map[string]ComponentSchema, len(componentSchemaList))
	for _, s := range componentSchemaList {
		s.Description = componentDescriptions[s.Type]
		m[s.Type] = s
	}
	return m
}()

func LookupComponentSchema(nodeType string) (ComponentSchema, bool) {
	s, ok := componentSchemaMap[nodeType]
	if !ok {
		return ComponentSchema{}, false
	}
	s.Events = slices.Clone(s.Events)
	s.Props = slices.Clone(s.Props)
	return s, true
}

func ComponentSchemas() []ComponentSchema {
	out := make([]ComponentSchema, len(componentSchemaList))
	for i, s := range componentSchemaList {
		s.Description = componentDescriptions[s.Type]
		s.Events = slices.Clone(s.Events)
		s.Props = slices.Clone(s.Props)
		out[i] = s
	}
	return out
}

func KnownComponentTypes() []string {
	out := make([]string, len(componentSchemaList))
	for i, s := range componentSchemaList {
		out[i] = s.Type
	}
	return out
}

func RequiresNodeID(nodeType string, props map[string]any, isFocusable bool) bool {
	if s, ok := componentSchemaMap[nodeType]; ok && s.RequiresID {
		return true
	}
	return isFocusable || FlagMap(props, "modal")
}

func IsKnownComponentType(nodeType string) bool {
	_, ok := componentSchemaMap[nodeType]
	return ok
}

func ValidateProp(nodeID, k string, v any, total *int) error {
	switch k {
	case "grid_columns", "grid_rows":
		return validateGridTracks(k, v, total)
	case "anchor":
		if _, err := ParseAnchor(v); err != nil {
			return err
		}
	case "width", "height", "basis", "min_width", "max_width", "min_height", "max_height", "top", "right", "bottom", "left":
		if s, ok := v.(string); ok {
			if s != "auto" {
				if !strings.HasSuffix(s, "%") {
					return fmt.Errorf("%s: invalid %s", nodeID, k)
				}
				f, e := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
				if e != nil || !Finite(f) || f < 0 || f > 10000 {
					return errors.New("invalid percentage")
				}
			}
		} else if f, ok := FloatVal(v); !ok || !Finite(f) || f < 0 || f > 1e6 {
			return fmt.Errorf("invalid %s", k)
		}
	case "grow", "shrink", "gap",
		"padding_top", "padding_right", "padding_bottom", "padding_left", "padding_x", "padding_y", "padding_horizontal", "padding_vertical",
		"margin_top", "margin_right", "margin_bottom", "margin_left", "margin_x", "margin_y", "margin_horizontal", "margin_vertical":
		if f, ok := FloatVal(v); !ok || !Finite(f) || f < 0 || f > 1e6 {
			return fmt.Errorf("invalid %s", k)
		}
	case "padding", "margin":
		if err := ValidateSidesProp(v, k); err != nil {
			return err
		}
	case "direction":
		if !validPropertyEnum(k, v) {
			return errors.New("invalid direction")
		}
	case "align", "align_self":
		if !validPropertyEnum("align", v) {
			return errors.New("invalid alignment")
		}
	case "justify":
		if !validPropertyEnum(k, v) {
			return errors.New("invalid justify")
		}
	case "position":
		if !validPropertyEnum(k, v) {
			return errors.New("invalid position")
		}
	case "layer":
		var ls string
		switch x := v.(type) {
		case Layer:
			ls = string(x)
		case string:
			ls = x
		default:
			return errors.New("layer must be string")
		}
		if ls != "" && !ValidLayer(ls) {
			return errors.New("invalid layer")
		}
		if total != nil {
			*total += len(ls)
		}
	case "axis":
		if !validPropertyEnum(k, v) {
			return errors.New("axis must be horizontal or vertical")
		}
	case "severity":
		if !validPropertyEnum(k, v) {
			return errors.New("severity must be neutral, info, success, warn or error")
		}
	case "form_action":
		if !validPropertyEnum(k, v) {
			return errors.New("form_action must be submit or cancel")
		}
	case "dialog_cancel":
		if _, ok := v.(bool); !ok {
			return errors.New("dialog_cancel must be boolean")
		}
	case "field_error":
		if id, ok := v.(string); !ok || len(id) == 0 || len(id) > MaxIDBytes {
			return errors.New("field_error requires a field ID up to 128 bytes")
		}
	case "ratio":
		if f, ok := FloatVal(v); !ok || !Finite(f) || f < 0 || f > 1 {
			return errors.New("ratio must be between 0 and 1")
		}
	case "split_size", "min_size":
		if f, ok := FloatVal(v); !ok || !Finite(f) || f < 0 || f > 1e6 || math.Trunc(f) != f {
			return fmt.Errorf("invalid %s", k)
		}
	case "ttl", "delay":
		if f, ok := FloatVal(v); !ok || !Finite(f) || f < 0 || f > 600000 || math.Trunc(f) != f {
			return fmt.Errorf("%s must be an integer from 0 to 600000 ms", k)
		}
	case "options":
		if _, err := ParseChoiceOptions(v); err != nil {
			return err
		}
	case "values":
		if err := validateChartValues(v); err != nil {
			return err
		}
	case "labels":
		if err := validateChartLabels(v); err != nil {
			return err
		}
	case "active", "value", "label", "on_highlight", "on_expand", "empty_text", "error_text", "text", "title", "bind", "source", "on_submit", "on_cancel", "on_change", "on_select", "on_click", "on_close", "on_backdrop_click", "on_focus", "on_blur", "on_key", "on_mouse", "on_hover", "on_leave", "fg", "bg", "hover_fg", "hover_bg", "underline_color", "url", "wrap", "nav_up", "nav_down", "nav_left", "nav_right", "border_style", "border_fg", "border_bg", "border_color", "title_fg", "cursor_prefix", "button_style", "prefix", "suffix", "selected_fg", "selected_bg", "backdrop", "current_dir", "path":
		s, ok := v.(string)
		if !ok {
			return fmt.Errorf("%s must be string", k)
		}
		if k == "url" && s != "" {
			if err := ValidateStyleURL(s); err != nil {
				return err
			}
		}
	case "underline_style":
		if err := validateUnderlineStyleValue(v, "", total); err != nil {
			return err
		}
	case "cursor_style":
		var cs string
		switch x := v.(type) {
		case CursorStyle:
			cs = string(x)
		case string:
			cs = x
		default:
			return errors.New("cursor_style must be string")
		}
		if cs != "" && !ValidCursorStyle(cs) {
			return errors.New("invalid cursor_style")
		}
		if total != nil {
			*total += len(cs)
		}
	case "style":
		if err := validateStyleValue(v, "", total); err != nil {
			return err
		}
	case "document":
		doc, ok := v.(StyledDocument)
		if !ok {
			return errors.New("document must be a StyledDocument")
		}
		if total != nil {
			*total += doc.ByteSize()
		}
	case "language":
		language, ok := v.(string)
		if !ok || len(language) > 64 || !validStyledSpanText(language) || strings.ContainsRune(language, '\t') {
			return errors.New("language must be a display label up to 64 bytes")
		}
		if total != nil {
			*total += len(language)
		}
	case "diff_mode":
		if !validPropertyEnum(k, v) {
			return errors.New("diff_mode must be auto, unified, or side_by_side")
		}
	case "collapse_context":
		if _, ok := v.(bool); !ok {
			return errors.New("collapse_context must be boolean")
		}
	case "highlight_lines":
		if err := validateHighlightLines(v); err != nil {
			return err
		}
	case "border":
		switch b := v.(type) {
		case bool, BorderSides:
		case map[string]any:
			if err := ValidateBorderMap(b); err != nil {
				return err
			}
		case string:
			switch strings.ToLower(b) {
			case "single", "rounded", "double", "thick", "heavy", "ascii", "none", "true", "false":
			default:
				return errors.New("invalid border style")
			}
		default:
			return errors.New("border must be boolean, string, BorderSides, or object")
		}
	case "border_sides":
		switch bs := v.(type) {
		case BorderSides:
		case map[string]any:
			if err := ValidateBorderMap(bs); err != nil {
				return err
			}
		default:
			return errors.New("border_sides must be BorderSides or object")
		}
	case "border_glyphs":
		if _, ok := v.(BorderGlyphs); !ok {
			return errors.New("border_glyphs must be BorderGlyphs")
		}
	case "required", "form_summary", "checked", "hidden", "disabled", "bold", "dim", "italic", "underline", "strikethrough", "reverse", "modal", "portal", "spatial_nav", "selected_bold", "focusable", "show_cursor", "selectable", "copy_on_select",
		"border_top", "border_right", "border_bottom", "border_left",
		"close_on_esc", "close_on_backdrop", "guard_activation", "auto_focus", "multi_select", "show_icons", "sticky_bottom", "overflow_x", "flex_wrap", "auto_height", "submit_on_enter", "always_filter", "loading", "sortable", "sort_desc", "command_palette":
		if _, ok := v.(bool); !ok {
			return fmt.Errorf("%s must be boolean", k)
		}
	case "item_height":
		if f, ok := FloatVal(v); !ok || !Finite(f) || f < 1 || f > 1e6 || math.Trunc(f) != f {
			return errors.New("invalid item_height")
		}
	case "count", "estimate_height", "overscan", "item_version":
		lo, hi := 0, MaxVirtualItems
		switch k {
		case "estimate_height":
			lo, hi = 1, MaxVirtualItemHeight
		case "overscan":
			hi = MaxVirtualOverscan
		case "item_version":
			hi = 1<<31 - 1
		}
		if f, ok := FloatVal(v); !ok || !Finite(f) || f < float64(lo) || f > float64(hi) || math.Trunc(f) != f {
			return fmt.Errorf("invalid %s", k)
		}
	case "show_scrollbar":
		if _, ok := v.(bool); !ok && v != "auto" {
			return errors.New("show_scrollbar must be boolean or \"auto\"")
		}
	case "selected", "arm_delay", "scroll_x", "sort_column":
		if f, ok := FloatVal(v); !ok || !Finite(f) || f < 0 || f > 1e6 || math.Trunc(f) != f {
			return fmt.Errorf("invalid %s", k)
		}
	case "nav":
		m, ok := v.(map[string]any)
		if !ok {
			return errors.New("nav must be object")
		}
		for dir, target := range m {
			if dir != "up" && dir != "down" && dir != "left" && dir != "right" {
				return errors.New("invalid nav direction")
			}
			if _, ok := target.(string); !ok {
				return fmt.Errorf("nav.%s must be string", dir)
			}
		}
	case "keymap":
		m, ok := v.(map[string]any)
		if !ok {
			return errors.New("keymap must be object")
		}
		for keyName, act := range m {
			if _, ok := act.(string); !ok {
				return fmt.Errorf("keymap[%q] action must be string", keyName)
			}
		}
	case "z_index":
		if f, ok := FloatVal(v); !ok || !Finite(f) || math.Abs(f) > 1e6 {
			return errors.New("invalid z_index")
		}
	case "editor_spans":
		spans, err := ParseEditorSpans(v)
		if err != nil {
			return err
		}
		if total != nil {
			for _, span := range spans {
				*total += 32 + len(span.FG) + len(span.BG) + len(span.Tag)
			}
		}
	case "spans":
		a, ok := v.([]any)
		if !ok {
			return errors.New("spans must be array")
		}
		for _, item := range a {
			m, ok := item.(map[string]any)
			if !ok {
				return errors.New("span must be object")
			}
			for key, value := range m {
				switch key {
				case "text", "fg", "bg", "underline_color", "url":
					s, ok := value.(string)
					if !ok {
						return errors.New("span string required")
					}
					if key == "url" && s != "" {
						if err := ValidateStyleURL(s); err != nil {
							return err
						}
					}
					if total != nil {
						*total += len(s)
					}
				case "bold", "dim", "italic", "underline", "strikethrough", "reverse":
					if _, ok := value.(bool); !ok {
						return fmt.Errorf("span %s must be boolean", key)
					}
				case "underline_style":
					if err := validateUnderlineStyleValue(value, "span ", total); err != nil {
						return err
					}
				case "style":
					if err := validateStyleValue(value, "span ", total); err != nil {
						return err
					}
				default:
					return errors.New("unknown span property")
				}
			}
		}
	case "items":
		if _, ok := v.([]any); !ok {
			return errors.New("items must be array")
		}
	case "columns", "rows", "show_header", "soft_wrap", "highlights", "filterable", "show_title", "show_status", "show_help", "show_pagination", "page_size", "query", "on_navigate", "allowed_extensions", "show_hidden", "file_allowed", "dir_allowed", "frames", "preset", "interval", "running", "percent", "animated", "duration", "gradient", "show_percentage", "fill", "empty", "page", "per_page", "total", "mode", "active_dot", "inactive_dot", "reset_key", "on_timeout", "keys", "full", "separator", "echo", "echo_character", "placeholder", "prompt", "char_limit", "suggestions", "show_suggestions", "validation_pattern", "validation_error", "line_numbers", "cursor_mode", "cursor_blink_speed", "char", "blink_speed", "show_size", "show_permissions", "show_line_numbers", "percent_format", "open_char", "close_char", "cursor_char", "branch_indent", "subsecond", "format":
	default:
		return unknownPropertyError{name: k}
	}
	if s, ok := v.(string); ok && total != nil {
		*total += len(s)
	}
	return nil
}

func ValidateTree(root *Node, validators ...func(*Node) error) (map[string]*Node, error) {
	ids := map[string]*Node{}
	count, total := 0, 0
	var walk func(*Node, int) error
	walk = func(n *Node, d int) (err error) {
		property := ""
		defer func() {
			var contextual *NodeError
			if err != nil && !errors.As(err, &contextual) {
				err = &NodeError{Node: n, Property: property, Err: err}
			}
		}()
		if n == nil {
			return errors.New("nil node")
		}
		count++
		if count > MaxNodes || d > MaxDepth {
			return errors.New("tree exceeds limits")
		}
		if !IsKnownComponentType(n.Type) {
			return errors.New("unknown component")
		}
		if n.ID != "" {
			if len(n.ID) > MaxIDBytes {
				return errors.New("id exceeds 128 bytes")
			}
			if ids[n.ID] != nil {
				return errors.New("duplicate id")
			}
			ids[n.ID] = n
		}
		if RequiresNodeID(n.Type, n.Props, Focusable(n)) && n.ID == "" {
			return fmt.Errorf("%s requires id", n.Type)
		}
		for k, v := range n.Props {
			property = k
			if err := ValidateProp(n.ID, k, v, &total); err != nil {
				return err
			}
		}
		property = ""
		for _, validate := range validators {
			if validate == nil {
				continue
			}
			if err := validate(n); err != nil {
				return err
			}
		}
		if total > MaxText {
			return errors.New("tree text exceeds 1 MiB")
		}
		for _, c := range n.Children {
			if e := walk(c, d+1); e != nil {
				return e
			}
		}
		return nil
	}
	err := walk(root, 0)
	var detail *NodeError
	if err != nil && errors.As(err, &detail) && detail.Path == "" {
		detail.Path = FormatNodePath(root, detail.Node, func(n *Node) []*Node { return n.Children }, func(n *Node) (string, string) {
			if modal, _ := n.Props["modal"].(bool); modal {
				return "modal", n.ID
			}
			return n.Type, n.ID
		})
	}
	return ids, err
}

func validateUnderlineStyleValue(v any, prefix string, total *int) error {
	var us string
	switch x := v.(type) {
	case UnderlineStyle:
		us = string(x)
	case string:
		us = x
	default:
		return fmt.Errorf("%sunderline_style must be string", prefix)
	}
	if us != "" && !ValidUnderlineStyle(us) {
		return errors.New("invalid underline_style")
	}
	if total != nil {
		*total += len(us)
	}
	return nil
}

func validateStyleValue(v any, prefix string, total *int) error {
	switch x := v.(type) {
	case Style:
		if err := x.Validate(); err != nil {
			return err
		}
		if total != nil {
			*total += len(x.fg) + len(x.bg) + len(x.underlineColor) + len(x.url)
		}
	case map[string]any:
		parsed, err := StyleFromMap(x)
		if err != nil {
			return err
		}
		if total != nil {
			*total += len(parsed.fg) + len(parsed.bg) + len(parsed.underlineColor) + len(parsed.url)
		}
	default:
		return fmt.Errorf("%sstyle must be Style or object", prefix)
	}
	return nil
}
