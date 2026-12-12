---
title: API Reference
description: GoDoc package index, generated component schema catalog, JSON Schema, and Lua Language Server (LuaLS) type definitions for LugoTUI v0.5.0.
---

# API Reference

## Go Packages (`pkg.go.dev`)

LugoTUI exposes its public Go API through three packages with zero CGO dependencies:

| Package | Purpose | Reference |
| --- | --- | --- |
| `github.com/VintlGvard/LugoTUI` | Root facade re-exporting constructors, options, runtime, styles, Markdown/diff helpers, and theme tokens. | [pkg.go.dev/github.com/VintlGvard/LugoTUI](https://pkg.go.dev/github.com/VintlGvard/LugoTUI) |
| `github.com/VintlGvard/LugoTUI/tui` | Core public runtime, `Program`, DSL builders, `Options`, and `StyledDocument` / `MarkdownStream` helpers. | [pkg.go.dev/github.com/VintlGvard/LugoTUI/tui](https://pkg.go.dev/github.com/VintlGvard/LugoTUI/tui) |
| `github.com/VintlGvard/LugoTUI/tuitest` | Deterministic in-memory `Pilot` harness with `VirtualClock`, keyboard/mouse/paste simulation, and bounds assertions. | [pkg.go.dev/github.com/VintlGvard/LugoTUI/tuitest](https://pkg.go.dev/github.com/VintlGvard/LugoTUI/tuitest) |

## Generated Schema & Lua References

`internal/core` is the single source of truth for component kinds, properties, events, and editor annotations:

- [Component Schema Catalog](/docs/component-schema) — canonical properties, types, defaults, and events for all widget types
- [Component JSON Schema](https://github.com/VintlGvard/LugoTUI/blob/main/docs/component-schema.json) — machine-readable JSON Schema (`docs/component-schema.json`)
- [LuaLS Type Annotations](https://github.com/VintlGvard/LugoTUI/blob/main/docs/lugotui.d.lua) — `require("ui")` and `host` editor annotations (`docs/lugotui.d.lua`)
- [Go and Lua API Parity](/docs/go-lua-parity) — capability mapping and language boundaries
- [Agent IPC v1 Wire Contract](/docs/socket-protocol) — JSON Lines socket methods and error codes
