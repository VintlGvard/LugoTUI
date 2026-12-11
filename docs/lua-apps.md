# Multi-file Lua applications

Without a Lua filesystem, `require("ui")` is the only supported import. Existing `RunApp(path)`, `RunSource(source)` and `--app path` keep that behavior. To enable local modules, opt in explicitly:

```go
err := lugotui.RunApp("app.lua", lugotui.WithLuaRoot("./my-app"))
```

```sh
lugotui --lua-root ./my-app --app app.lua
```

For embedded files, pass the desired subtree (e.g. an `fs.Sub` of `embed.FS`) as `lugotui.WithLuaFS(fsys)`. Both options also work with `RunSource`. Choose one filesystem option, not both. `AppFile` is a slash-separated `.lua` path relative to the selected root, not relative to the working directory. Imports resolve from the root, never from the importer, process environment, or working directory.

`require("components.header")` reads `components/header.lua`. Module names contain ASCII letters, digits, underscores or hyphens in nonempty dot-separated segments, at most 128 bytes in total. The loader executes each module once per VM, passing its name as the first argument. It caches the first return value (`nil` becomes `true`, `false` is cached as-is). Modules can import other modules; declare all new dependencies in the entry chunk, module initialization, or the initial `view` function. Actions can require already-loaded modules, but cannot load new files. A failed initialization import invalidates the candidate even if Lua catches the error.

The entry and modules share the existing 250 ms Lua initialization deadline and a total of 1 MiB of source. At most 64 modules and 16 nested imports are allowed. Paths, source sizes and regular-file type are checked before parsing. Cycle diagnostics include the import chain. The sandbox exposes no `package`, native module loader, arbitrary filesystem or network API.

`WithLuaRoot` pins the selected directory for the life of the program. It permits relative symlinks that stay inside the root; it rejects absolute symlinks and links that escape. Use a dedicated local directory, not a root populated with host bind mounts, hard links to sensitive files, virtual filesystems, or device files. `WithLuaFS` accepts a **trusted Go capability**: the caller must supply a filesystem that confines its own `Open` calls and returns promptly. Use `WithLuaRoot` for a mutable host directory; `os.DirFS` alone is not a symlink containment boundary. Go file I/O and parser work are synchronous; arbitrary Go FS methods are not forcibly interrupted by the Lua deadline.

These options are not serialized into the separate Linux `--sandbox` worker. Standalone `Load` and `Runtime.Reload(source)` take source only; for multi-file apps use `Program.Reload` or F5.

## Watching files

An application started from a host file, with or without `WithLuaRoot`, polls every 150 ms by default. Inline source, `WithLuaFS`, and Pure Go apps do not poll by default. To opt in for a mutable `fs.FS` or change the interval, use `WithHotReloadInterval(d)` (CLI: `--hot-reload-interval=300ms`). A nonpositive interval disables polling, but manual reload still works. `--check` and `--snapshot` never start a watcher.

One ticker checks the entry and every loaded dependency, including nested imports. It waits for one unchanged poll before trying a reload and periodically checks content digests to catch same-size edits that preserve modification time. A rejected reload preserves the last working view and watches the files attempted by the failed load, including missing imports. A successful reload stops watching paths the new app no longer uses.

## What reload commits

Reload builds a separate Lua VM and validates the tree, model, actions, and Go slots. Before publishing, it rechecks the content and file metadata for the entry and all modules it read. This detects edits during a build, but is not a filesystem-wide snapshot: use an atomic deployment mechanism if multiple files must be released together.

On rejection the running VM, view, model, theme, pending paste and tasks remain active. On success the new VM starts with the existing model and the newly declared appearance; compatible widget IDs and types keep editor state and focus where possible. The old VM, pending paste and generation-owned tasks are closed or cancelled. Lua actions and module caches are rebuilt. Bundle declarations can set values in the candidate model, but cannot read or write the host clipboard or change the terminal mode during initialization. Initialization host events are discarded.

Focus callbacks run **after** the swap. An error there can be reported, but does not roll back an already committed reload. Trusted Go slot builders and custom filesystems must be prompt and avoid irreversible effects during a build.

## Theme and named styles

```lua
local ui = require("ui")
return {
  api_version = 1,
  theme = { foreground = "#d8dee9", surface_background = "#1d2432" },
  styles = { card = { fg = "#88c0d0", bold = true, underline_style = "solid" } },
  view = ui.text{ id = "intro", text = "Hello", style = "card", bold = false },
}
```

Theme keys are the Go `Theme` fields in `snake_case`. A nonempty declaration overrides the corresponding `WithTheme` values; unset tokens use the existing semantic fallbacks. An empty color or zero `scrim_alpha` inherits the base. Go `Runtime.SetTheme` still replaces the live theme and sets the base for the next reload.

For `style = "name"`, the renderer applies theme defaults, then the named `Style`, then direct properties (`fg`, `bold`, etc.). Explicit `false` overrides a named attribute. The old inline `style = { ... }` is unchanged. Names must exist in the current Lua app, including in `ui.patch` and `ui.replace`. Unknown styles, theme keys and invalid declarations reject the candidate. A module returning `{theme = ..., styles = ...}` can be imported with `require` and watched like any other module; deleting declarations falls back to the Go base rather than the previous Lua appearance.

## Watching model changes

`watch = { key = function(old, new) ... end }` observes committed model changes, not initialization, reload, or intermediate writes. A deleted or previously absent value is `nil`. An action or Go `Batch` yields at most one call per changed key, in sorted key order. All callbacks for that commit share one follow-up transaction and a 50 ms Lua deadline. They can stage host events, retained patches and changes to other model keys; their final writes cannot change any watched key.

A watch error is reported as `action committed; watch: ...`: the original commit is not rolled back. Before its own commit, the follow-up rolls back model changes, patches, Lua upvalues and staged events as a group. An external effect already performed after a commit cannot be undone. Go state observers and the original transaction's effects run before the Lua follow-up.

## Reactive views

Use `render = function(state) return ... end` **instead of** `view` to opt in. `state` is a detached snapshot of the draft model and includes preceding writes in the current transaction. Use `ui.set` in an action or a watcher to change it. Host mutations, clipboard I/O and dispatch are unavailable from `render`; ordinary Lua computations and detached table edits are allowed. A failed render rolls back Lua globals/upvalues and staged changes with the transaction. An invalid resize retains the last valid view and lays it out at the new size. Only a render that read the viewport (`ui.viewport_size()` or `ui.breakpoint()`) runs again for resize. Draw never calls `render`.

The first and subsequent calls to `render` have an interruptible 50 ms execution deadline. Import dependencies in the entry/module initialization, outside `render`. Only previously loaded imports may be used inside it. Trusted native builders must still return promptly. Retained `view` accepts patches and replacements as before; reactive views change structure through the model, not `ui.patch` or `ui.replace`.

Within `render`, `ui.memo("key", function() return node end)` uses the same successful-render cache as Go. A hit does not call the builder or reconvert its subtree; change a key to reflect changes to values captured by the builder. Keep widget IDs stable to preserve widget state and focus. Place a memo result at most once in the returned tree and configure it inside its builder. Outside a reactive render, `ui.memo` remains a validated, uncached builder call.

`ui.pending_chord()` reads the current key prefix (`""` when none). `ui.viewport_size()` returns effective width and height in cells. `ui.is_at_bottom(id)` reads measured scroll geometry from the current tree: a valid, not-yet-measured target returns `false`; an unknown or non-scrollable ID raises an error. Scroll writes are available in actions and watchers, not in initialization or render. `ui.scroll_to(id, y)` and `ui.scroll_to(id, x, y)` take integer cell offsets, `ui.scroll_to_bottom(id)` follows the bottom, and `ui.scroll_to_index(id, index)` takes a **one-based** virtual-list index. Writes validate the final tree and clamp to fresh layout geometry.

See the [Go and Lua parity table](go-lua-parity.md) for constructor aliases and boundaries. Use `ui.scoped_id(scope, key)` for stable IDs. `ui.parse_markdown(source, width)` and `stream:document(width)` also accept `{width = ..., theme = ...}`; `ui.plain_text(document)` returns the original display text without style metadata.

## Lua Language Server

Copy [lugotui.d.lua](lugotui.d.lua) from the LugoTUI version you build against into a library directory for your editor. For example, put it in `../lugotui-types/` relative to your Lua project, and add this `.luarc.json` in the project:

```json
{
  "runtime.version": "Lua 5.1",
  "workspace.library": ["../lugotui-types"]
}
```

The annotation file describes `require("ui")` and `host`; it is not a runtime module or a directory to pass to `--lua-root`. Annotate an app table with `---@type Lugo.ReactiveApp` or `---@type Lugo.RetainedApp` for checking of application and callback fields. From the Lua project, run `lua-language-server --check=. --checklevel=Warning` (verified with LuaLS 3.19.2). Also run the app's `--check` or Go host's headless check: a type check does not validate the mounted tree or runtime policy.

Regenerate after changing component metadata or Lua signatures:

```sh
go test ./internal/script/lua -run '^TestLuaLSReference$' -update-luals
```

The normal Go test suite (including CI) checks the generated file byte-for-byte, requires type metadata for all properties in the catalog, and compares the listed `ui` functions with the loaded module.

## Runnable example

From the repository root, run `go run ./examples/reactive` for a multi-file Lua app with a Go editor slot and `go run ./examples/reactive -go` for the same scene in Pure Go. Type a draft, press Tab and Enter to save; resize the terminal to exercise the reactive viewport. In Lua mode edit `examples/reactive/scene/appearance.lua` to change the theme or named heading style without losing the draft. `-check` validates either variant without a terminal. For an embedded Lua filesystem that needs no checkout at runtime, see [Harbor Log](../examples/reference/README.md).
