---
layout: home
title: LugoTUI — Declarative TUI Framework for Go and Lua
description: Declarative terminal UI (TUI) framework for Go 1.24+ and Lua 5.1 with reactive rendering, 150 ms hot reload, rich widgets, AI-agent IPC/DevTools, and zero CGO.

hero:
  name: LugoTUI
  text: Declarative TUI framework for Go & Lua
  tagline: Reactive rendering, 150 ms Lua hot reload, rich Markdown & code widgets, deterministic tuitest.Pilot, and built-in AI-agent IPC — with zero CGO.
  image:
    src: /social-preview.png
    alt: LugoTUI Harbor Log terminal interface with Markdown streaming and DiffView
  actions:
    - theme: brand
      text: Quickstart
      link: /quickstart
    - theme: alt
      text: Widget Gallery
      link: /docs/widget-gallery
    - theme: alt
      text: vs Bubble Tea / OpenTUI / tview
      link: /docs/comparison
    - theme: alt
      text: GitHub
      link: https://github.com/VintlGvard/LugoTUI

features:
  - title: Pure Go, Lua, or Hybrid Slots
    details: Build in fluent Go (WithView / WithViewFunc), retained or reactive Lua (render(state)), or mount native Go widgets inside Lua layouts via WithSlot and ui.slot.
  - title: Rich Terminal Widgets & Layout
    details: Flexbox with wrap, CSS-like Grid, Split, Tabs, anchored overlays, stacked Dialog/ConfirmDialog, VirtualList, MarkdownStream, CodeBlock, DiffView, and Canvas.
  - title: Live Hot Reload & Rollback
    details: File-backed Lua views reload in ~150 ms across multi-file module graphs, migrating compatible widget state and keeping the last valid UI on validation errors.
  - title: Built-in AI-Agent Tooling
    details: Opt-in local JSON Lines IPC (--socket), F12 DevTools inspector (Tree, Runtime, Events, Model), Linux bubblewrap sandbox, and an installable Agent Skill.
  - title: Deterministic Testing
    details: Drive real keyboard, paste, mouse, resize, and virtual-clock assertions in memory with tuitest.Pilot and validate headless layouts via --check and --snapshot.
  - title: Zero CGO & Compact Footprint
    details: Audited v0.5.0 static Linux/amd64 CLI binary measures 8.04 MiB stripped with <= 15.91 MiB idle PTY RSS across all four runtime modes.
---

<div class="lugo-spec-row">
  <span class="lugo-spec-pill">Go 1.24+ · CGO_ENABLED=0</span>
  <span class="lugo-spec-pill">v0.5.0</span>
  <span class="lugo-spec-pill">8.04 MiB CLI</span>
  <span class="lugo-spec-pill">15.91 MiB idle RSS</span>
  <span class="lugo-spec-pill">MPL-2.0</span>
</div>

## Live terminal walkthrough

<div class="lugo-terminal-frame">
  <img src="/docs/assets/demo.gif" alt="LugoTUI v0.5.0 terminal demo showing Harbor Log, Markdown streaming, Command Palette, Offline AI Chat, Reactive Lua, and DevTools" />
</div>

## Try it in seconds

Run the bundled interactive catalog without cloning the repository:

```sh
go install github.com/VintlGvard/LugoTUI/cmd/lugotui@latest
lugotui
```

Or add the Go library (`github.com/VintlGvard/LugoTUI`) to your project:

```sh
go get github.com/VintlGvard/LugoTUI@latest
```

For coding agents (`Antigravity`, `Claude Code`, `Codex`, `Cursor`, `OpenCode`):

```sh
npx skills add VintlGvard/LugoTUI
```

## Real application captures

<div class="lugo-shot-grid">
  <a class="lugo-shot-card" href="./docs/widget-gallery.html">
    <img src="/docs/assets/gallery/harbor-log.png" alt="Harbor Log hybrid Go/Lua workspace" />
    <strong>Harbor Log (Hybrid Go/Lua)</strong>
    <span>MarkdownStream, DiffView, Select, multiline composer, and ToastHost.</span>
  </a>
  <a class="lugo-shot-card" href="./examples/ai_chat/README.html">
    <img src="/docs/assets/gallery/ai-chat.png" alt="Offline AI Chat example" />
    <strong>Offline AI Chat</strong>
    <span>Reactive WithViewFunc, simulated MarkdownStream, and fenced Go code highlighting.</span>
  </a>
  <a class="lugo-shot-card" href="./docs/dev-tools.html">
    <img src="/docs/assets/gallery/devtools-inspector.png" alt="Live F12 DevTools inspector" />
    <strong>F12 DevTools Inspector</strong>
    <span>Inspect committed node trees, bounds, clip rects, frame timings, and event categories.</span>
  </a>
</div>
