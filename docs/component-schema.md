# Component schema catalog

Generated from `internal/core/schema.go`. Lists component-specific metadata; common and legacy properties are described in [Widgets](widgets.md). `custom` is Go-only. [`slot`](hybrid-slots.md) is a Lua declaration with a strict layout-property allowlist, resolved by a Go host before it enters the live tree.

| Type | Category | Focusable by default | Requires ID | Properties | Events |
| --- | --- | --- | --- | --- | --- |
| `badge` | primitive | false | false | text, severity |  |
| `bar_chart` | primitive | false | false | values, labels, empty_text |  |
| `box` | container | false | false | border, border_sides, border_style, border_fg, border_bg, border_color, padding, margin, modal, close_on_esc, on_close, backdrop, close_on_backdrop, on_backdrop_click, guard_activation, arm_delay, layer, portal, focusable, keymap, on_key, flex_wrap | on_close, on_backdrop_click |
| `button` | primitive | true | true | text, bind, button_style, prefix, suffix, on_click, keymap, on_key, form_action, dialog_cancel | on_click, on_key |
| `checkbox` | primitive | true | true | label, bind, checked, on_change, required | on_change |
| `column` | container | false | false | gap, align, justify, padding, margin, keymap, on_key, flex_wrap |  |
| `cursor` | primitive | true | true | mode, char, blink_speed, cursor_style |  |
| `custom` | primitive | false | false | focusable, keymap, on_key |  |
| `divider` | primitive | false | false | axis, title |  |
| `filepicker` | collection | true | true | items, source, current_dir, allowed_extensions, show_hidden, file_allowed, dir_allowed, show_size, show_permissions, selected, on_select, on_change, on_navigate | on_select, on_change, on_navigate |
| `form` | container | false | true | gap, padding, on_submit, on_cancel | on_submit, on_cancel |
| `grid` | container | false | false | grid_columns, grid_rows, gap, align, padding, margin, keymap, on_key |  |
| `help` | primitive | true | true | keys, full, separator |  |
| `input` | editor | true | true | text, bind, placeholder, prompt, wrap, auto_height, echo, echo_character, char_limit, editor_spans, suggestions, show_suggestions, validation_pattern, validation_error, cursor_mode, cursor_blink_speed, cursor_char, cursor_style, on_change, on_submit, required | on_change, on_submit, on_key |
| `list` | collection | true | true | items, source, selected, item_height, filterable, always_filter, query, loading, empty_text, error_text, show_title, show_status, show_help, show_pagination, page_size, title, on_select, on_change, on_highlight, command_palette, keys | on_select, on_change, on_highlight |
| `overlay` | container | false | false | padding, margin, modal, close_on_esc, on_close, backdrop, close_on_backdrop, on_backdrop_click, guard_activation, arm_delay, layer, portal, keymap, on_key | on_close, on_backdrop_click |
| `paginator` | primitive | true | true | page, per_page, total, mode, active_dot, inactive_dot, on_change | on_change |
| `panel` | container | false | false | title, title_fg, border, border_sides, border_style, border_fg, border_bg, border_color, padding, margin, modal, close_on_esc, on_close, backdrop, close_on_backdrop, on_backdrop_click, guard_activation, arm_delay, layer, portal, keymap, on_key | on_close, on_backdrop_click |
| `progress` | primitive | false | true | percent, animated, duration, gradient, show_percentage, percent_format, fill, empty |  |
| `radio_group` | primitive | true | true | axis, bind, options, value, on_change, required | on_change |
| `row` | container | false | false | gap, align, justify, padding, margin, keymap, on_key, flex_wrap |  |
| `scroll` | container | true | true | gap, align, justify, padding, margin, spatial_nav, keymap, on_key, sticky_bottom, show_scrollbar, overflow_x, scroll_x |  |
| `select` | composite | true | true | bind, options, value, placeholder, filterable, on_change, required | on_change |
| `slot` | container | false | true | width, height, min_width, min_height, max_width, max_height, grow, shrink, basis, align, align_self, justify, padding, padding_top, padding_right, padding_bottom, padding_left, padding_x, padding_y, padding_horizontal, padding_vertical, margin, margin_top, margin_right, margin_bottom, margin_left, margin_x, margin_y, margin_horizontal, margin_vertical, position, top, right, bottom, left, z_index, hidden, anchor, layer, portal |  |
| `sparkline` | primitive | false | false | values, empty_text |  |
| `spinner` | primitive | false | true | frames, preset, interval, running |  |
| `split` | container | true | true | axis, ratio, split_size, min_size |  |
| `stopwatch` | primitive | true | true | running, interval, subsecond, format, reset_key, on_change | on_change |
| `switch` | primitive | true | true | label, bind, checked, on_change, required | on_change |
| `tabs` | container | true | true | axis, active, bind, on_change | on_change |
| `table` | collection | true | true | columns, rows, source, show_header, selected, spatial_nav, sortable, sort_column, sort_desc, multi_select, empty_text, on_select, on_change | on_select, on_change |
| `text` | primitive | false | false | text, bind, spans, wrap, selectable, copy_on_select, style, bold, dim, italic, underline, underline_style, underline_color, strikethrough, reverse, url, fg, bg, field_error, form_summary |  |
| `textarea` | editor | true | true | text, bind, placeholder, prompt, wrap, char_limit, editor_spans, line_numbers, auto_height, submit_on_enter, cursor_mode, cursor_blink_speed, cursor_char, cursor_style, validation_pattern, validation_error, on_change, on_submit, required | on_change, on_submit, on_key |
| `timer` | primitive | true | true | duration, running, interval, subsecond, format, reset_key, on_timeout, on_change | on_timeout, on_change |
| `toast` | primitive | false | true | text, severity, ttl |  |
| `toast_host` | container | false | false | width, height, right, bottom, gap |  |
| `tooltip` | primitive | false | true | text, anchor, delay, ttl, wrap |  |
| `tree` | collection | true | true | items, source, selected, branch_indent, open_char, close_char, show_icons, filterable, query, empty_text, spatial_nav, on_select, on_change, on_expand | on_select, on_change, on_expand |
| `viewport` | collection | true | true | text, bind, document, language, diff_mode, collapse_context, soft_wrap, show_line_numbers, highlights, highlight_lines, sticky_bottom, show_scrollbar, scroll_x, selectable, copy_on_select, spatial_nav, on_change | on_change |
| `virtual_list` | collection | true | true | count, items, source, render_item, item_height, estimate_height, overscan, item_version, selected, sticky_bottom, show_scrollbar, empty_text, on_select, on_change | on_select, on_change |

## Composite constructors

Constructors expand into canonical nodes; raw tree and IPC schemas use those node types.

| Go | Lua | Root node | Constructor fields |
| --- | --- | --- | --- |
| `Dialog` | `ui.dialog` | `panel` | id, title, body (widget), actions (widget array), panel properties |
| `ConfirmDialog` | `ui.confirm_dialog` | `panel` | id, title, text, on_confirm, on_cancel, panel properties |
| `CommandPalette` | `ui.command_palette` | `panel` | id, title, keys (Help/KeyBinding metadata; defaults to registered bindings), panel properties |
