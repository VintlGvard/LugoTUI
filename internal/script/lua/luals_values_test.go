package lua

const luaLSValueTypes = `---@meta ui
--- Generated from the LugoTUI schema. For regeneration see docs/lua-apps.md.

---@alias Lugo.Value nil|boolean|number|string|Lugo.Value[]|table<string, Lugo.Value>
---@alias Lugo.State table<string, Lugo.Value>
---@alias Lugo.Size number|string
---@alias Lugo.UnderlineStyle "none"|"solid"|"double"|"curly"|"dotted"|"dashed"
---@alias Lugo.CursorStyle "default"|"block"|"bar"|"underline"|"blinking_block"|"steady_block"|"blinking_bar"|"steady_bar"|"blinking_underline"|"steady_underline"
---@alias Lugo.BorderStyle "single"|"rounded"|"double"|"thick"|"heavy"|"ascii"|"none"|"true"|"false"
---@alias Lugo.Action fun(event: Lugo.Event?)
---@alias Lugo.Watch fun(old: Lugo.Value, new: Lugo.Value)
---@alias Lugo.Render fun(state: Lugo.State): Lugo.Node
---@alias Lugo.View Lugo.Node|fun(): Lugo.Node
---@alias Lugo.Patch table<string, Lugo.Value|Lugo.Document>

---@class Lugo.Event
---@field id? string
---@field action? string
---@field value? Lugo.Value
---@field index? integer
---@field reason? string
---@field [string] Lugo.Value

---@class Lugo.AppBase
---@field api_version? 1 # Default: 1
---@field theme? Lugo.Theme
---@field styles? table<string, Lugo.Style>
---@field watch? table<string, Lugo.Watch>
---@field actions? table<string, Lugo.Action>
---@field keymap? table<string, string>
---@field spatial_nav? boolean

---@class Lugo.RetainedApp: Lugo.AppBase
---@field view Lugo.View

---@class Lugo.ReactiveApp: Lugo.AppBase
---@field render Lugo.Render

---@alias Lugo.App Lugo.RetainedApp|Lugo.ReactiveApp

---@class Lugo.Style
---@field reset? boolean
---@field fg? string
---@field bg? string
---@field bold? boolean
---@field dim? boolean
---@field italic? boolean
---@field underline? boolean
---@field underline_style? Lugo.UnderlineStyle
---@field underline_color? string
---@field strikethrough? boolean
---@field reverse? boolean
---@field url? string

---@class Lugo.Span: Lugo.Style
---@field text string
---@field style? Lugo.Style

---@class Lugo.Line
---@field spans Lugo.Span[]

---@class Lugo.Document

---@class Lugo.MarkdownOptions
---@field width? integer
---@field theme? Lugo.Theme

---@class Lugo.MarkdownStream
---@field append fun(self: Lugo.MarkdownStream, chunk: string)
---@field set_text fun(self: Lugo.MarkdownStream, source: string)
---@field finalize fun(self: Lugo.MarkdownStream)
---@field source fun(self: Lugo.MarkdownStream): string
---@field document fun(self: Lugo.MarkdownStream, options?: integer|Lugo.MarkdownOptions): Lugo.Document

---@class Lugo.DispatchOptions
---@field debounce? boolean
---@field replace? boolean

---@class Lugo.BorderSides
---@field top? boolean
---@field right? boolean
---@field bottom? boolean
---@field left? boolean

---@class Lugo.BorderGlyphs
---@field top? string
---@field right? string
---@field bottom? string
---@field left? string
---@field top_left? string
---@field top_right? string
---@field bottom_left? string
---@field bottom_right? string

---@class Lugo.Insets
---@field top? number
---@field right? number
---@field bottom? number
---@field left? number
---@field x? number
---@field y? number
---@field horizontal? number
---@field vertical? number

---@class Lugo.Anchor
---@field target? string
---@field target_id? string
---@field placement? "below"|"above"|"left"|"right"|"cursor" # Default: "below"
---@field offset_x? integer
---@field offset_y? integer
---@field flip? boolean # Default: true
---@field clamp? boolean # Default: true

---@class Lugo.Highlight
---@field start integer
---@field ["end"] integer

---@class Lugo.EditorSpan: Lugo.Highlight
---@field fg? string
---@field bg? string
---@field bold? boolean
---@field italic? boolean
---@field atomic? boolean
---@field tag? string

---@class Lugo.ListItem
---@field id? string
---@field text? string
---@field description? string
---@field detail? string
---@field group? string
---@field search_terms? string[]
---@field boost? number
---@field disabled? boolean
---@field value? Lugo.Value

---@class Lugo.TreeItem
---@field id? string
---@field text? string
---@field expanded? boolean
---@field lazy? boolean
---@field icon? string
---@field children? (string|Lugo.TreeItem)[]

---@class Lugo.FileEntry
---@field text? string
---@field name? string
---@field path? string
---@field is_dir? boolean
---@field size? integer|string
---@field permissions? string

---@class Lugo.ColumnSpec
---@field title? string
---@field width? Lugo.Size
---@field align? "left"|"center"|"right"

---@class Lugo.TableRow
---@field id? string
---@field cells Lugo.Value[]

---@class Lugo.Choice
---@field value string
---@field label? string
---@field disabled? boolean

---@class Lugo.Key
---@field keys string[]
---@field description string
---@field action? string
---@field category? string
---@field disabled? boolean
`
