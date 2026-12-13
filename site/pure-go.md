---
title: Pure Go Guide
description: Build declarative, reactive, and zero-CGO terminal UIs in Pure Go with LugoTUI's fluent View DSL, WithViewFunc, Memo, Canvas, and tuitest.Pilot.
---

# Pure Go Development

LugoTUI ships a fluent, type-safe Go DSL (`github.com/VintlGvard/LugoTUI`) built on top of `tcell` with zero CGO (`CGO_ENABLED=0`). Choose between retained trees (`QuickView` / `WithView`) and reactive state-derived views (`QuickViewFunc` / `WithViewFunc`).

<!--@include: ./quickstart.md#go-->

## DSL Constructors & Layout Primitives

Start with a `Column` for vertical flow and a `Row` for horizontal flow. Set `Gap` on the parent and `Grow` on the child that should take spare space. Give interactive nodes stable IDs so focus and tests survive layout changes.

See the [constructor list](/docs/widgets#constructors), [grid and wrapping](/docs/widgets#grid-and-wrapping-flex-containers), [memoization](/docs/widgets#memoizing-a-subtree-in-a-go-viewfunc) and [custom Canvas API](/docs/widgets#custom-canvas-api-canvas).

## Further reading

- [Full Widgets & Contract Guide](/docs/widgets)
- [Architecture & Transaction Ownership](/docs/architecture)
- [Harbor Log Reference App](/examples/reference/README)
- [Offline AI Chat Example](/examples/ai_chat/README)
