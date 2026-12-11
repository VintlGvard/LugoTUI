# DevTools and validation diagnostics

Enable the local inspector with `lugotui --app app.lua --dev-tools` or `WithDevTools()` in a Go host. Press F12 to toggle it. To change the key, add `--dev-tools-key ctrl+f12` or use `WithDevToolsKey("ctrl+f12")`. A reserved quit or reload chord cannot be the toggle. When the inspector is closed, application input and modal scope take precedence, so choose a key your app does not already consume.

Try [Harbor Log](../examples/reference/README.md) with `-dev-tools`: open Handoff with `F3 r`, then open the inspector. Tab switches tabs, arrows or PgUp/PgDn move through the listing, and Esc closes the inspector without closing the dialog. While open, it takes keyboard, mouse and paste input; it does not change application focus or add a focus scope.

| Tab | What it reads |
| --- | --- |
| Tree | Up to 512 committed nodes, in tree order. It outlines the current node's `Rect` and `Clip` on the live screen. |
| Runtime | Current focus, pending chord, viewport and scroll geometry, and up to 32 entries per scope or overlay list. Frame metrics describe the last completed draw: `layoutUs`, `paintUs`, `flushUs`, `dirtyCells` and `nodeCount`. |
| Events | The last 64 categories of commands and host events, with sequence, origin and outcome. No action names, input text, payloads, clipboard or error messages. Only committed host events are included. |
| Model | Empty by default. A trusted Go app may allow actual non-secret scalar paths with `WithDevToolsModelPaths([]string{"status", "ready"})`. Paths are literal, not patterns, and limited to 24 paths, 8 segments each and 64 bytes per segment. Strings are sanitized and bounded, and password and hidden-echo bindings remain redacted even when explicitly allowed. |

Keep secrets out of component IDs, filenames and other structural labels; redaction is not a license to expose such fields. The inspector reads committed data, not a draft transaction. Capture runs while the panel is open or debug IPC is explicitly enabled, with no additional periodic wakeup. Custom renderers must delegate to `Runtime.Draw` to get the overlay and frame measurements.

## Local socket metrics

Local DevTools do not enable IPC. With an existing [local socket](socket-protocol.md), add `--debug-ipc` or `WithIPCDebug(true)` for read-only `inspect_metrics`. It exposes timing and event categories, not the node inspector or model. No new write methods are enabled. Both tools are unavailable in the Linux process sandbox; debug IPC also requires a live run, not `--check` or `--snapshot`.

## Diagnosing an invalid node

A validation error can identify a path such as `root > modal#connect > input#key`. Trust a Lua line only when the engine has provenance, for example a named `ui.patch`, `ui.patch_all` or `ui.replace` callsite. A literal table without known provenance does not get an invented line. Unknown property diagnostics omit the submitted spelling and value and can instead suggest a nearby schema property. The internal `NodeError` wrapper preserves the underlying Go error via `Unwrap`; its prose is not a machine contract. In IPC, branch on the error `code`, not the message. Arbitrary errors from app code are not generally secret-redacted.
