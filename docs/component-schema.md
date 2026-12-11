# Component schema catalog

Generated from `internal/core`. See also [JSON Schema](component-schema.json), [LuaLS](lugotui.d.lua), and [Widgets](widgets.md). Lua-specific types in the catalog may have a narrower JSON representation or no JSON representation. Legacy property combinations and runtime cross-field checks are not fully described by JSON Schema.

| Type | Category | Focusable by default | Requires ID | Description |
| --- | --- | --- | --- | --- |
| [`badge`](#badge) | primitive | false | false | Short themed status label. |
| [`bar_chart`](#bar_chart) | primitive | false | false | Labeled horizontal bars for numeric values. |
| [`box`](#box) | container | false | false | General container with optional border, key bindings or modal behavior. |
| [`button`](#button) | primitive | true | true | Focusable action with keyboard and mouse activation. |
| [`checkbox`](#checkbox) | primitive | true | true | Boolean field shown as a check box. |
| [`column`](#column) | container | false | false | Vertical flex container. |
| [`cursor`](#cursor) | primitive | true | true | Focusable cursor marker with configurable shape and blink behavior. |
| [`custom`](#custom) | primitive | false | false | Go-only component drawn through the Canvas interface. |
| [`divider`](#divider) | primitive | false | false | Horizontal or vertical separator with an optional title. |
| [`filepicker`](#filepicker) | collection | true | true | Navigable collection of caller-supplied directory and file entries. |
| [`form`](#form) | container | false | true | Scope for field bindings, validation and submit or cancel actions. |
| [`grid`](#grid) | container | false | false | Container sized by explicit row and column tracks. |
| [`help`](#help) | primitive | true | true | Summary of application shortcuts. |
| [`input`](#input) | editor | true | true | Single-line editor with optional masking and suggestions. |
| [`list`](#list) | collection | true | true | Selectable list, optionally filtered or paginated. |
| [`overlay`](#overlay) | container | false | false | Container for stacked children and optional modal behavior. |
| [`paginator`](#paginator) | primitive | true | true | Keyboard-navigable page indicator. |
| [`panel`](#panel) | container | false | false | Titled container typically rendered with a border. |
| [`progress`](#progress) | primitive | false | true | Progress bar with optional animation and percentage label. |
| [`radio_group`](#radio_group) | primitive | true | true | Mutually exclusive choices bound to one value. |
| [`row`](#row) | container | false | false | Horizontal flex container. |
| [`scroll`](#scroll) | container | true | true | Scrollable container which clips its children to a viewport. |
| [`select`](#select) | composite | true | true | Choice field with a runtime-managed suggestion popup. |
| [`slot`](#slot) | container | false | true | Named Lua insertion point for a Go-provided subtree. |
| [`sparkline`](#sparkline) | primitive | false | false | Compact inline graph of numeric samples. |
| [`spinner`](#spinner) | primitive | false | true | Animated activity indicator. |
| [`split`](#split) | container | true | true | Resizable two-pane container. |
| [`stopwatch`](#stopwatch) | primitive | true | true | Elapsed-time counter. |
| [`switch`](#switch) | primitive | true | true | Boolean field shown as a switch. |
| [`tabs`](#tabs) | container | true | true | Selection bar for named child panels. |
| [`table`](#table) | collection | true | true | Selectable tabular data with optional headers and sorting. |
| [`text`](#text) | primitive | false | false | Plain or styled terminal text. |
| [`textarea`](#textarea) | editor | true | true | Multiline text editor. |
| [`timer`](#timer) | primitive | true | true | Countdown with an optional timeout action. |
| [`toast`](#toast) | primitive | false | true | Transient status notification. |
| [`toast_host`](#toast_host) | container | false | false | Container for stacking notifications. |
| [`tooltip`](#tooltip) | primitive | false | true | Delayed label anchored to another node. |
| [`tree`](#tree) | collection | true | true | Expandable hierarchy of selectable entries. |
| [`viewport`](#viewport) | collection | true | true | Scrollable plain, styled, code, or diff content. |
| [`virtual_list`](#virtual_list) | collection | true | true | Windowed list which renders only visible and overscan rows. |

## Shared properties

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `align_self` | `"start"\|"center"\|"end"\|"stretch"` | — | Cross-axis alignment override for this node. |
| `anchor` | `Lugo.Anchor` | — | Placement relative to an existing node or its cursor. |
| `auto_focus` | `boolean` | — | Request focus when this node is mounted. |
| `basis` | `Lugo.Size` | — | Initial size on the flex main axis. |
| `bg` | `string` | — | Background color. |
| `bold` | `boolean` | — | Use a bold terminal style. |
| `border` | `Lugo.BorderStyle\|boolean\|Lugo.BorderSides` | — | Enable or configure the border. |
| `border_bg` | `string` | — | Border background color. |
| `border_bottom` | `boolean` | — | Draw the bottom border. |
| `border_color` | `string` | — | Legacy border foreground color alias. |
| `border_fg` | `string` | — | Border foreground color. |
| `border_glyphs` | `Lugo.BorderGlyphs` | — | Explicit glyphs for border edges and corners. |
| `border_left` | `boolean` | — | Draw the left border. |
| `border_right` | `boolean` | — | Draw the right border. |
| `border_sides` | `Lugo.BorderSides` | — | Set which border edges are drawn. |
| `border_style` | `Lugo.BorderStyle` | — | Named border glyph preset. |
| `border_top` | `boolean` | — | Draw the top border. |
| `bottom` | `Lugo.Size` | — | Inset from the bottom edge. |
| `direction` | `"row"\|"column"` | — | Main axis used by a flex container. |
| `disabled` | `boolean` | `false` | Exclude this node from interactive activation. |
| `dim` | `boolean` | — | Use a dim terminal style. |
| `fg` | `string` | — | Foreground color. |
| `focusable` | `boolean` | — | Override whether the node can receive keyboard focus. |
| `grow` | `number` | `0` | Weight for distributing unused space on the main axis. |
| `height` | `Lugo.Size` | — | Requested height before layout constraints. |
| `hidden` | `boolean` | `false` | Exclude the node and its descendants from layout and painting. |
| `hover_bg` | `string` | — | Background color when hovered. |
| `hover_fg` | `string` | — | Foreground color when hovered. |
| `italic` | `boolean` | — | Use an italic terminal style. |
| `layer` | `"base"\|"popup"\|"dialog"\|"toast"\|"critical"` | — | Semantic overlay plane controlling paint and hit order. |
| `left` | `Lugo.Size` | — | Inset from the left edge. |
| `margin` | `number\|number[]\|Lugo.Insets` | — | External spacing for one or more edges in cells. |
| `margin_bottom` | `number` | — | External spacing on the bottom edge. |
| `margin_horizontal` | `number` | — | External spacing on both horizontal edges. |
| `margin_left` | `number` | — | External spacing on the left edge. |
| `margin_right` | `number` | — | External spacing on the right edge. |
| `margin_top` | `number` | — | External spacing on the top edge. |
| `margin_vertical` | `number` | — | External spacing on both vertical edges. |
| `margin_x` | `number` | — | Alias for horizontal margin. |
| `margin_y` | `number` | — | Alias for vertical margin. |
| `max_height` | `Lugo.Size` | — | Maximum height constraint. |
| `max_width` | `Lugo.Size` | — | Maximum width constraint. |
| `min_height` | `Lugo.Size` | — | Minimum height constraint. |
| `min_width` | `Lugo.Size` | — | Minimum width constraint. |
| `nav` | `table<string, string>` | — | Explicit directional focus targets. |
| `nav_down` | `string` | — | Focus target below this node. |
| `nav_left` | `string` | — | Focus target to the left of this node. |
| `nav_right` | `string` | — | Focus target to the right of this node. |
| `nav_up` | `string` | — | Focus target above this node. |
| `on_blur` | `string` | — | Action dispatched on blur. |
| `on_focus` | `string` | — | Action dispatched on focus. |
| `on_hover` | `string` | — | Action dispatched on hover. |
| `on_leave` | `string` | — | Action dispatched on leave. |
| `on_mouse` | `string` | — | Action dispatched on mouse. |
| `padding` | `number\|number[]\|Lugo.Insets` | — | Internal spacing for one or more edges in cells. |
| `padding_bottom` | `number` | — | Internal spacing on the bottom edge. |
| `padding_horizontal` | `number` | — | Internal spacing on both horizontal edges. |
| `padding_left` | `number` | — | Internal spacing on the left edge. |
| `padding_right` | `number` | — | Internal spacing on the right edge. |
| `padding_top` | `number` | — | Internal spacing on the top edge. |
| `padding_vertical` | `number` | — | Internal spacing on both vertical edges. |
| `padding_x` | `number` | — | Alias for horizontal padding. |
| `padding_y` | `number` | — | Alias for vertical padding. |
| `portal` | `boolean` | — | Paint this node in the overlay index rather than its parent's paint pass. |
| `position` | `"relative"\|"absolute"` | `"relative"` | Participate in flow or use absolute insets. |
| `reverse` | `boolean` | — | Use a reverse-video terminal style. |
| `right` | `Lugo.Size` | — | Inset from the right edge. |
| `shrink` | `number` | — | Weight for reducing size when available space is insufficient. |
| `strikethrough` | `boolean` | — | Draw text with a strike line. |
| `style` | `Lugo.Style\|string` | — | Inline style or a named Lua style. |
| `top` | `Lugo.Size` | — | Inset from the top edge. |
| `underline` | `boolean` | — | Draw an underline using the terminal style. |
| `underline_color` | `string` | — | Underline color where supported. |
| `underline_style` | `Lugo.UnderlineStyle` | — | Underline pattern where supported. |
| `url` | `string` | — | Safe hyperlink target for the displayed text. |
| `width` | `Lugo.Size` | — | Requested width before layout constraints. |
| `z_index` | `number` | — | Paint and hit priority within the overlay plane. |

## badge

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `severity` | `"neutral"\|"info"\|"success"\|"warn"\|"error"` | — | Semantic status color or emphasis. |
| `text` | `string` | — | Text content or initial editor value. |

## bar_chart

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `empty_text` | `string` | — | Placeholder when the data set has no visible entries. |
| `labels` | `string[]` | — | Labels paired with numeric chart samples. |
| `values` | `number[]` | — | Numeric samples plotted by the component. |

## box

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `arm_delay` | `integer` | — | Extra modal activation guard time in milliseconds. |
| `backdrop` | `string` | — | Treatment of the area behind a modal, or a color override. |
| `close_on_backdrop` | `boolean` | — | Close the modal on a recognized backdrop click. |
| `close_on_esc` | `boolean` | — | Close the active modal on an unhandled Escape. |
| `flex_wrap` | `boolean` | `false` | Move children to another flex line when needed. |
| `guard_activation` | `boolean` | — | Guard a newly opened modal against an activation from the previous scope. |
| `keymap` | `table<string, string>` | — | Map of key sequences to action names. |
| `modal` | `boolean` | — | Trap application focus and input within this scope when active. |
| `on_backdrop_click` | `string` | — | Action dispatched on backdrop click. |
| `on_close` | `string` | — | Action dispatched on close. |
| `on_key` | `string` | — | Action dispatched on key. |

## button

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `bind` | `string` | — | Model key storing the component value. |
| `button_style` | `"plain"\|"filled"\|"chevrons"\|"parens"` | — | Named button appearance. |
| `dialog_cancel` | `boolean` | — | Mark the button as the dialog's cancel action. |
| `form_action` | `"submit"\|"cancel"` | — | Submit or cancel the enclosing form. |
| `keymap` | `table<string, string>` | — | Map of key sequences to action names. |
| `on_click` | `string` | — | Action dispatched on click. |
| `on_key` | `string` | — | Action dispatched on key. |
| `prefix` | `string` | — | Text drawn before the label. |
| `suffix` | `string` | — | Text drawn after the label. |
| `text` | `string` | — | Text content or initial editor value. |

## checkbox

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `bind` | `string` | — | Model key storing the component value. |
| `checked` | `boolean` | — | Initial boolean value when no bound value overrides it. |
| `label` | `string` | — | Visible label for the component. |
| `on_change` | `string` | — | Action dispatched on change. |
| `required` | `boolean` | — | Require a nonempty field for form submission. |

## column

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `align` | `"start"\|"center"\|"end"\|"stretch"` | — | Child alignment on the cross axis. |
| `flex_wrap` | `boolean` | `false` | Move children to another flex line when needed. |
| `gap` | `number` | — | Space between children in cells. |
| `justify` | `"start"\|"center"\|"end"\|"space-between"\|"space-around"` | — | Distribute children on the main axis. |
| `keymap` | `table<string, string>` | — | Map of key sequences to action names. |
| `on_key` | `string` | — | Action dispatched on key. |

## cursor

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `blink_speed` | `integer` | — | Cursor blink interval in milliseconds. |
| `char` | `string` | — | Glyph painted by the cursor component. |
| `cursor_style` | `Lugo.CursorStyle` | — | Native or emulated terminal cursor shape. |
| `mode` | `"blink"\|"static"\|"hidden"\|"hide"` | `"blink"` | Display mode for this component. |

## custom

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `keymap` | `table<string, string>` | — | Map of key sequences to action names. |
| `on_key` | `string` | — | Action dispatched on key. |

## divider

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `axis` | `"horizontal"\|"vertical"` | — | Horizontal or vertical orientation. |
| `title` | `string` | — | Title displayed by the component. |

## filepicker

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `allowed_extensions` | `string[]` | — | File extensions included by the picker. |
| `current_dir` | `string` | — | Directory label or navigation position supplied by the host. |
| `dir_allowed` | `boolean` | — | Allow directory entries to be selected. |
| `file_allowed` | `boolean` | — | Allow file entries to be selected. |
| `items` | `(string\|Lugo.FileEntry)[]` | — | Inline data backing the collection. |
| `on_change` | `string` | — | Action dispatched on change. |
| `on_navigate` | `string` | — | Action dispatched on navigate. |
| `on_select` | `string` | — | Action dispatched on select. |
| `selected` | `integer` | — | Selected entry index. |
| `show_hidden` | `boolean` | — | Include entries flagged as hidden. |
| `show_permissions` | `boolean` | — | Display supplied file permissions. |
| `show_size` | `boolean` | — | Display supplied file sizes. |
| `source` | `string` | — | Model key containing the collection data. |

## form

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `gap` | `number` | — | Space between children in cells. |
| `on_cancel` | `string` | — | Action dispatched on cancel. |
| `on_submit` | `string` | — | Action dispatched on submit. |

## grid

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `align` | `"start"\|"center"\|"end"\|"stretch"` | — | Child alignment on the cross axis. |
| `gap` | `number` | — | Space between children in cells. |
| `grid_columns` | `Lugo.Size[]` | — | Column sizing tracks. |
| `grid_rows` | `Lugo.Size[]` | — | Row sizing tracks. |
| `keymap` | `table<string, string>` | — | Map of key sequences to action names. |
| `on_key` | `string` | — | Action dispatched on key. |

## help

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `full` | `boolean` | — | Show the full shortcut list. |
| `keys` | `Lugo.Key[]` | — | Shortcut descriptors for help or command palette entries. |
| `separator` | `string` | — | Text placed between displayed shortcuts. |

## input

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `auto_height` | `boolean` | `false` | Grow an editor to fit measured content, within its constraints. |
| `bind` | `string` | — | Model key storing the component value. |
| `char_limit` | `integer` | — | Maximum editor length in grapheme clusters. |
| `cursor_blink_speed` | `integer` | — | Editor cursor blink interval in milliseconds. |
| `cursor_char` | `string` | — | Glyph used for the editor cursor when configured. |
| `cursor_mode` | `"blink"\|"static"\|"hidden"\|"hide"` | `"blink"` | Editor cursor visibility and blinking. |
| `cursor_style` | `Lugo.CursorStyle` | — | Native or emulated terminal cursor shape. |
| `echo` | `"normal"\|"password"\|"none"` | — | Control how input text is displayed and exported. |
| `echo_character` | `string` | — | Display glyph for masked input. |
| `editor_spans` | `Lugo.EditorSpan[]` | — | Styled ranges over editor content. |
| `on_change` | `string` | — | Action dispatched on change. |
| `on_key` | `string` | — | Action dispatched on key. |
| `on_submit` | `string` | — | Action dispatched on submit. |
| `placeholder` | `string` | — | Text shown when the field is empty. |
| `prompt` | `string` | — | Text prepended to the editor's visible content. |
| `required` | `boolean` | — | Require a nonempty field for form submission. |
| `show_suggestions` | `boolean` | — | Display editor suggestions when available. |
| `suggestions` | `string[]` | — | Candidate strings shown by the editor. |
| `text` | `string` | — | Text content or initial editor value. |
| `validation_error` | `string` | — | Message to display when a supplied validation pattern fails. |
| `validation_pattern` | `string` | — | Regular expression for validating editor text. |
| `wrap` | `"none"\|"char"\|"word"` | — | How text wraps into additional display lines. |

## list

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `always_filter` | `boolean` | — | Keep the collection filter editor visible. |
| `command_palette` | `boolean` | — | Enable command palette behavior for this list. |
| `empty_text` | `string` | — | Placeholder when the data set has no visible entries. |
| `error_text` | `string` | — | Message displayed for a collection error. |
| `filterable` | `boolean` | — | Allow users to filter available choices. |
| `item_height` | `integer` | — | Requested row height in cells. |
| `items` | `(string\|Lugo.ListItem)[]` | — | Inline data backing the collection. |
| `keys` | `Lugo.Key[]` | — | Shortcut descriptors for help or command palette entries. |
| `loading` | `boolean` | — | Show that collection data is loading. |
| `on_change` | `string` | — | Action dispatched on change. |
| `on_highlight` | `string` | — | Action dispatched on highlight. |
| `on_select` | `string` | — | Action dispatched on select. |
| `page_size` | `integer` | — | Maximum number of collection rows per page. |
| `query` | `string` | — | Initial or controlled collection filter text. |
| `selected` | `integer` | — | Selected entry index. |
| `show_help` | `boolean` | — | Display keyboard help for the collection. |
| `show_pagination` | `boolean` | — | Display the current page and page count. |
| `show_status` | `boolean` | — | Display collection status information. |
| `show_title` | `boolean` | — | Display the collection title. |
| `source` | `string` | — | Model key containing the collection data. |
| `title` | `string` | — | Title displayed by the component. |

## overlay

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `arm_delay` | `integer` | — | Extra modal activation guard time in milliseconds. |
| `backdrop` | `string` | — | Treatment of the area behind a modal, or a color override. |
| `close_on_backdrop` | `boolean` | — | Close the modal on a recognized backdrop click. |
| `close_on_esc` | `boolean` | — | Close the active modal on an unhandled Escape. |
| `guard_activation` | `boolean` | — | Guard a newly opened modal against an activation from the previous scope. |
| `keymap` | `table<string, string>` | — | Map of key sequences to action names. |
| `modal` | `boolean` | — | Trap application focus and input within this scope when active. |
| `on_backdrop_click` | `string` | — | Action dispatched on backdrop click. |
| `on_close` | `string` | — | Action dispatched on close. |
| `on_key` | `string` | — | Action dispatched on key. |

## paginator

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `active_dot` | `string` | — | Marker for the current page. |
| `inactive_dot` | `string` | — | Marker for pages other than the current one. |
| `mode` | `"numeric"\|"dots"` | `"numeric"` | Display mode for this component. |
| `on_change` | `string` | — | Action dispatched on change. |
| `page` | `integer` | — | Current page index. |
| `per_page` | `integer` | — | Number of records per page. |
| `total` | `integer` | — | Total number of records used in page calculations. |

## panel

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `arm_delay` | `integer` | — | Extra modal activation guard time in milliseconds. |
| `backdrop` | `string` | — | Treatment of the area behind a modal, or a color override. |
| `close_on_backdrop` | `boolean` | — | Close the modal on a recognized backdrop click. |
| `close_on_esc` | `boolean` | — | Close the active modal on an unhandled Escape. |
| `guard_activation` | `boolean` | — | Guard a newly opened modal against an activation from the previous scope. |
| `keymap` | `table<string, string>` | — | Map of key sequences to action names. |
| `modal` | `boolean` | — | Trap application focus and input within this scope when active. |
| `on_backdrop_click` | `string` | — | Action dispatched on backdrop click. |
| `on_close` | `string` | — | Action dispatched on close. |
| `on_key` | `string` | — | Action dispatched on key. |
| `title` | `string` | — | Title displayed by the component. |
| `title_fg` | `string` | — | Title foreground color. |

## progress

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `animated` | `boolean` | — | Animate changes instead of jumping to the final value. |
| `duration` | `integer` | — | Countdown or transition duration in milliseconds. |
| `empty` | `string` | — | Unfilled progress bar glyph. |
| `fill` | `string` | — | Filled progress bar glyph. |
| `gradient` | `string[]` | — | Colors used across the painted region. |
| `percent` | `number` | — | Progress expressed as a ratio from zero to one. |
| `percent_format` | `string` | — | Format string used to display a percentage. |
| `show_percentage` | `boolean` | — | Display a numeric progress label. |

## radio_group

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `axis` | `"horizontal"\|"vertical"` | — | Horizontal or vertical orientation. |
| `bind` | `string` | — | Model key storing the component value. |
| `on_change` | `string` | — | Action dispatched on change. |
| `options` | `(string\|Lugo.Choice)[]` | — | Available choices and their values. |
| `required` | `boolean` | — | Require a nonempty field for form submission. |
| `value` | `string` | — | Initial or controlled value of a choice field. |

## row

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `align` | `"start"\|"center"\|"end"\|"stretch"` | — | Child alignment on the cross axis. |
| `flex_wrap` | `boolean` | `false` | Move children to another flex line when needed. |
| `gap` | `number` | — | Space between children in cells. |
| `justify` | `"start"\|"center"\|"end"\|"space-between"\|"space-around"` | — | Distribute children on the main axis. |
| `keymap` | `table<string, string>` | — | Map of key sequences to action names. |
| `on_key` | `string` | — | Action dispatched on key. |

## scroll

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `align` | `"start"\|"center"\|"end"\|"stretch"` | — | Child alignment on the cross axis. |
| `gap` | `number` | — | Space between children in cells. |
| `justify` | `"start"\|"center"\|"end"\|"space-between"\|"space-around"` | — | Distribute children on the main axis. |
| `keymap` | `table<string, string>` | — | Map of key sequences to action names. |
| `on_key` | `string` | — | Action dispatched on key. |
| `overflow_x` | `boolean` | `false` | Enable horizontal scrolling of overflow. |
| `scroll_x` | `integer` | — | Starting or controlled horizontal scroll offset in cells. |
| `show_scrollbar` | `boolean\|"auto"` | `false` | Show the scrollbar, hide it, or show it on overflow. |
| `spatial_nav` | `boolean` | — | Use directional focus navigation in this component. |
| `sticky_bottom` | `boolean` | `false` | Follow appended content while at the bottom. |

## select

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `bind` | `string` | — | Model key storing the component value. |
| `filterable` | `boolean` | — | Allow users to filter available choices. |
| `on_change` | `string` | — | Action dispatched on change. |
| `options` | `(string\|Lugo.Choice)[]` | — | Available choices and their values. |
| `placeholder` | `string` | — | Text shown when the field is empty. |
| `required` | `boolean` | — | Require a nonempty field for form submission. |
| `value` | `string` | — | Initial or controlled value of a choice field. |

## slot

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `align` | `"start"\|"center"\|"end"\|"stretch"` | — | Child alignment on the cross axis. |
| `align_self` | `"start"\|"center"\|"end"\|"stretch"` | — | Cross-axis alignment override for this node. |
| `anchor` | `Lugo.Anchor` | — | Placement relative to an existing node or its cursor. |
| `basis` | `Lugo.Size` | — | Initial size on the flex main axis. |
| `bottom` | `Lugo.Size` | — | Inset from the bottom edge. |
| `grow` | `number` | `0` | Weight for distributing unused space on the main axis. |
| `height` | `Lugo.Size` | — | Requested height before layout constraints. |
| `hidden` | `boolean` | `false` | Exclude the node and its descendants from layout and painting. |
| `justify` | `"start"\|"center"\|"end"\|"space-between"\|"space-around"` | — | Distribute children on the main axis. |
| `layer` | `"base"\|"popup"\|"dialog"\|"toast"\|"critical"` | — | Semantic overlay plane controlling paint and hit order. |
| `left` | `Lugo.Size` | — | Inset from the left edge. |
| `margin` | `number\|number[]\|Lugo.Insets` | — | External spacing for one or more edges in cells. |
| `margin_bottom` | `number` | — | External spacing on the bottom edge. |
| `margin_horizontal` | `number` | — | External spacing on both horizontal edges. |
| `margin_left` | `number` | — | External spacing on the left edge. |
| `margin_right` | `number` | — | External spacing on the right edge. |
| `margin_top` | `number` | — | External spacing on the top edge. |
| `margin_vertical` | `number` | — | External spacing on both vertical edges. |
| `margin_x` | `number` | — | Alias for horizontal margin. |
| `margin_y` | `number` | — | Alias for vertical margin. |
| `max_height` | `Lugo.Size` | — | Maximum height constraint. |
| `max_width` | `Lugo.Size` | — | Maximum width constraint. |
| `min_height` | `Lugo.Size` | — | Minimum height constraint. |
| `min_width` | `Lugo.Size` | — | Minimum width constraint. |
| `padding` | `number\|number[]\|Lugo.Insets` | — | Internal spacing for one or more edges in cells. |
| `padding_bottom` | `number` | — | Internal spacing on the bottom edge. |
| `padding_horizontal` | `number` | — | Internal spacing on both horizontal edges. |
| `padding_left` | `number` | — | Internal spacing on the left edge. |
| `padding_right` | `number` | — | Internal spacing on the right edge. |
| `padding_top` | `number` | — | Internal spacing on the top edge. |
| `padding_vertical` | `number` | — | Internal spacing on both vertical edges. |
| `padding_x` | `number` | — | Alias for horizontal padding. |
| `padding_y` | `number` | — | Alias for vertical padding. |
| `portal` | `boolean` | — | Paint this node in the overlay index rather than its parent's paint pass. |
| `position` | `"relative"\|"absolute"` | `"relative"` | Participate in flow or use absolute insets. |
| `right` | `Lugo.Size` | — | Inset from the right edge. |
| `shrink` | `number` | — | Weight for reducing size when available space is insufficient. |
| `top` | `Lugo.Size` | — | Inset from the top edge. |
| `width` | `Lugo.Size` | — | Requested width before layout constraints. |
| `z_index` | `number` | — | Paint and hit priority within the overlay plane. |

## sparkline

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `empty_text` | `string` | — | Placeholder when the data set has no visible entries. |
| `values` | `number[]` | — | Numeric samples plotted by the component. |

## spinner

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `frames` | `string[]` | — | Glyph frames in the animation cycle. |
| `interval` | `integer` | — | Update interval in milliseconds. |
| `preset` | `string` | — | Named animation preset. |
| `running` | `boolean` | — | Run the clock or animation. |

## split

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `axis` | `"horizontal"\|"vertical"` | — | Horizontal or vertical orientation. |
| `min_size` | `integer` | — | Minimum size of a split pane in cells. |
| `ratio` | `number` | — | Fraction of available split space allocated to the first pane. |
| `split_size` | `integer` | — | Explicit first-pane size in cells, overriding the ratio. |

## stopwatch

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `format` | `"clock"\|"duration"\|"compact"` | — | Display format for elapsed or remaining time. |
| `interval` | `integer` | — | Update interval in milliseconds. |
| `on_change` | `string` | — | Action dispatched on change. |
| `reset_key` | `string` | — | Key that resets the time counter. |
| `running` | `boolean` | — | Run the clock or animation. |
| `subsecond` | `boolean` | — | Include subsecond time in the counter display. |

## switch

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `bind` | `string` | — | Model key storing the component value. |
| `checked` | `boolean` | — | Initial boolean value when no bound value overrides it. |
| `label` | `string` | — | Visible label for the component. |
| `on_change` | `string` | — | Action dispatched on change. |
| `required` | `boolean` | — | Require a nonempty field for form submission. |

## tabs

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `active` | `string` | — | Currently active tab or choice. |
| `axis` | `"horizontal"\|"vertical"` | — | Horizontal or vertical orientation. |
| `bind` | `string` | — | Model key storing the component value. |
| `on_change` | `string` | — | Action dispatched on change. |

## table

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `columns` | `Lugo.ColumnSpec[]` | — | Table column titles, widths and alignment. |
| `empty_text` | `string` | — | Placeholder when the data set has no visible entries. |
| `multi_select` | `boolean` | — | Allow more than one collection entry to be selected. |
| `on_change` | `string` | — | Action dispatched on change. |
| `on_select` | `string` | — | Action dispatched on select. |
| `rows` | `(string[]\|Lugo.TableRow)[]` | — | Inline table row data. |
| `selected` | `integer` | — | Selected entry index. |
| `show_header` | `boolean` | — | Display table column headers. |
| `sort_column` | `integer` | — | Column index used for sorting. |
| `sort_desc` | `boolean` | — | Sort in descending rather than ascending order. |
| `sortable` | `boolean` | — | Allow the table to sort by column. |
| `source` | `string` | — | Model key containing the collection data. |
| `spatial_nav` | `boolean` | — | Use directional focus navigation in this component. |

## text

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `bind` | `string` | — | Model key storing the component value. |
| `copy_on_select` | `boolean` | `false` | Copy text after a completed selection when supported. |
| `field_error` | `string` | — | ID of the field whose error this node displays. |
| `form_summary` | `boolean` | — | Display the enclosing form's validation summary. |
| `selectable` | `boolean` | — | Allow selection of displayed text. |
| `spans` | `Lugo.Span[]` | — | Inline text segments with individual styles. |
| `text` | `string` | — | Text content or initial editor value. |
| `wrap` | `"none"\|"char"\|"word"` | — | How text wraps into additional display lines. |

## textarea

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `auto_height` | `boolean` | `false` | Grow an editor to fit measured content, within its constraints. |
| `bind` | `string` | — | Model key storing the component value. |
| `char_limit` | `integer` | — | Maximum editor length in grapheme clusters. |
| `cursor_blink_speed` | `integer` | — | Editor cursor blink interval in milliseconds. |
| `cursor_char` | `string` | — | Glyph used for the editor cursor when configured. |
| `cursor_mode` | `"blink"\|"static"\|"hidden"\|"hide"` | `"blink"` | Editor cursor visibility and blinking. |
| `cursor_style` | `Lugo.CursorStyle` | — | Native or emulated terminal cursor shape. |
| `editor_spans` | `Lugo.EditorSpan[]` | — | Styled ranges over editor content. |
| `line_numbers` | `boolean` | — | Display line numbers in the editor. |
| `on_change` | `string` | — | Action dispatched on change. |
| `on_key` | `string` | — | Action dispatched on key. |
| `on_submit` | `string` | — | Action dispatched on submit. |
| `placeholder` | `string` | — | Text shown when the field is empty. |
| `prompt` | `string` | — | Text prepended to the editor's visible content. |
| `required` | `boolean` | — | Require a nonempty field for form submission. |
| `submit_on_enter` | `boolean` | — | Submit the editor on Enter instead of inserting a line break. |
| `text` | `string` | — | Text content or initial editor value. |
| `validation_error` | `string` | — | Message to display when a supplied validation pattern fails. |
| `validation_pattern` | `string` | — | Regular expression for validating editor text. |
| `wrap` | `"none"\|"char"\|"word"` | — | How text wraps into additional display lines. |

## timer

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `duration` | `integer` | — | Countdown or transition duration in milliseconds. |
| `format` | `"clock"\|"duration"\|"compact"` | — | Display format for elapsed or remaining time. |
| `interval` | `integer` | — | Update interval in milliseconds. |
| `on_change` | `string` | — | Action dispatched on change. |
| `on_timeout` | `string` | — | Action dispatched on timeout. |
| `reset_key` | `string` | — | Key that resets the time counter. |
| `running` | `boolean` | — | Run the clock or animation. |
| `subsecond` | `boolean` | — | Include subsecond time in the counter display. |

## toast

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `severity` | `"neutral"\|"info"\|"success"\|"warn"\|"error"` | — | Semantic status color or emphasis. |
| `text` | `string` | — | Text content or initial editor value. |
| `ttl` | `integer` | — | Visibility timeout in milliseconds. |

## toast_host

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `gap` | `number` | — | Space between children in cells. |

## tooltip

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `delay` | `integer` | — | Delay before showing a tooltip in milliseconds. |
| `text` | `string` | — | Text content or initial editor value. |
| `ttl` | `integer` | — | Visibility timeout in milliseconds. |
| `wrap` | `"none"\|"char"\|"word"` | — | How text wraps into additional display lines. |

## tree

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `branch_indent` | `integer` | — | Indentation in cells per tree level. |
| `close_char` | `string` | — | Marker for an expanded tree branch. |
| `empty_text` | `string` | — | Placeholder when the data set has no visible entries. |
| `filterable` | `boolean` | — | Allow users to filter available choices. |
| `items` | `(string\|Lugo.TreeItem)[]` | — | Inline data backing the collection. |
| `on_change` | `string` | — | Action dispatched on change. |
| `on_expand` | `string` | — | Action dispatched on expand. |
| `on_select` | `string` | — | Action dispatched on select. |
| `open_char` | `string` | — | Marker for a collapsed tree branch. |
| `query` | `string` | — | Initial or controlled collection filter text. |
| `selected` | `integer` | — | Selected entry index. |
| `show_icons` | `boolean` | — | Display icons next to entries. |
| `source` | `string` | — | Model key containing the collection data. |
| `spatial_nav` | `boolean` | — | Use directional focus navigation in this component. |

## viewport

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `bind` | `string` | — | Model key storing the component value. |
| `collapse_context` | `boolean` | `false` | Collapse unchanged context in a diff. |
| `copy_on_select` | `boolean` | `false` | Copy text after a completed selection when supported. |
| `diff_mode` | `"auto"\|"unified"\|"side_by_side"` | — | Choose automatic, unified or side-by-side diff layout. |
| `document` | `Lugo.Document` | — | Structured styled content instead of plain text. |
| `highlight_lines` | `number[]` | — | Line numbers to emphasize in code content. |
| `highlights` | `Lugo.Highlight[]` | — | Highlight ranges within viewport text. |
| `language` | `string` | — | Display label for code language. |
| `on_change` | `string` | — | Action dispatched on change. |
| `scroll_x` | `integer` | — | Starting or controlled horizontal scroll offset in cells. |
| `selectable` | `boolean` | — | Allow selection of displayed text. |
| `show_line_numbers` | `boolean` | — | Display line numbers next to viewport content. |
| `show_scrollbar` | `boolean\|"auto"` | `false` | Show the scrollbar, hide it, or show it on overflow. |
| `soft_wrap` | `boolean` | `false` | Wrap long viewport lines at the visible width. |
| `spatial_nav` | `boolean` | — | Use directional focus navigation in this component. |
| `sticky_bottom` | `boolean` | `false` | Follow appended content while at the bottom. |
| `text` | `string` | — | Text content or initial editor value. |

## virtual_list

| Property | Type | Default | Description |
| --- | --- | --- | --- |
| `count` | `integer` | — | Logical number of virtual rows. |
| `empty_text` | `string` | — | Placeholder when the data set has no visible entries. |
| `estimate_height` | `integer` | — | Estimated cell height of an unmeasured virtual row. |
| `item_height` | `integer` | — | Requested row height in cells. |
| `item_version` | `integer` | — | Caller-provided revision used to invalidate virtual row caches. |
| `items` | `Lugo.Value[]` | — | Inline data backing the collection. |
| `on_change` | `string` | — | Action dispatched on change. |
| `on_select` | `string` | — | Action dispatched on select. |
| `overscan` | `integer` | — | Virtual rows prepared just outside the visible window. |
| `render_item` | `fun(index: integer, width: integer, item: Lugo.Value): Lugo.Node` | — | Lua function producing a virtual row; not a JSON value. |
| `selected` | `integer` | — | Selected entry index. |
| `show_scrollbar` | `boolean\|"auto"` | `false` | Show the scrollbar, hide it, or show it on overflow. |
| `source` | `string` | — | Model key containing the collection data. |
| `sticky_bottom` | `boolean` | `false` | Follow appended content while at the bottom. |

## Composite constructors

Constructors expand into canonical nodes; raw tree and IPC schemas use those node types.

| Go | Lua | Root node | Constructor fields |
| --- | --- | --- | --- |
| `Dialog` | `ui.dialog` | `panel` | id, title, body (widget), actions (widget array), panel properties |
| `ConfirmDialog` | `ui.confirm_dialog` | `panel` | id, title, text, on_confirm, on_cancel, panel properties |
| `CommandPalette` | `ui.command_palette` | `panel` | id, title, keys (Help/KeyBinding metadata; defaults to registered bindings), panel properties |
