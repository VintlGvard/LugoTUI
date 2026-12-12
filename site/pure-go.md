---
title: Pure Go Guide
description: Build declarative, reactive, and zero-CGO terminal UIs in Pure Go with LugoTUI's fluent View DSL, WithViewFunc, Memo, Canvas, and tuitest.Pilot.
---

# Pure Go Development

LugoTUI ships a fluent, type-safe Go DSL (`github.com/VintlGvard/LugoTUI`) built on top of `tcell` with zero CGO (`CGO_ENABLED=0`). Choose between retained trees (`QuickView` / `WithView`) and reactive state-derived views (`QuickViewFunc` / `WithViewFunc`).

<!--@include: ../README.md{56,87}-->

## DSL Constructors & Layout Primitives

<!--@include: ../docs/widgets.md{20,180}-->

## Further reading

- [Full Widgets & Contract Guide](/docs/widgets)
- [Architecture & Transaction Ownership](/docs/architecture)
- [Harbor Log Reference App](/examples/reference/README)
- [Offline AI Chat Example](/examples/ai_chat/README)
