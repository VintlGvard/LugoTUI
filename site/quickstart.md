---
title: Quickstart
description: Run the LugoTUI catalog, hot reload a Lua file, then build and test a Go counter from an empty directory.
---

# Quickstart

With Go 1.24+, run the widget catalog from any directory. Press Tab to move focus and Ctrl+C to exit.

```sh
go run github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0
```

Prefer a [prebuilt CLI](/docs/install)? Start it with `lugotui`. For a Go project, [skip to the counter](#go-library).

<!--@include: ../README.md#start-->

<!--@include: ../README.md#go-->

## Try both languages

In a checkout, run `go run ./examples/trace`. Type a note, then change `details` to `true` in `examples/trace/trace.lua`. The chart changes around the Go input. [Reproduce the rollback test](/examples/README#request-trace).

## Next steps

- [CLI Installation & Checksums](/docs/install)
- [Pure Go Guide](/pure-go)
- [Multi-file Lua Apps & Hot Reload](/docs/lua-apps)
- [Hybrid Go/Lua Slots](/docs/hybrid-slots)
- [Runnable Examples](/examples/README)
