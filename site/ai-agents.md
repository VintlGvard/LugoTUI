---
title: AI Agent Integration
description: Integrate coding agents and automation with LugoTUI via local JSON Lines IPC, F12 DevTools, Linux bubblewrap sandboxing, and the LugoTUI Agent Skill.
---

# AI Agent Integration

LugoTUI is designed to be inspectable, testable, and automatable by coding agents without fragile screen scraping.

## Install the LugoTUI Agent Skill

Install the bundled `lugotui` skill directly from GitHub for compatible coding agents:

```sh
npx skills add VintlGvard/LugoTUI
```

Or read the canonical skill specification: [skills/lugotui/SKILL.md](/skills/lugotui/SKILL).

## Tooling surface

| Capability | Purpose | Guide |
| --- | --- | --- |
| **Local JSON Lines IPC (`--socket`)** | Semantic `snapshot`, revision-checked `apply`, action `message`, host `events`, and opt-in read-only `inspect_metrics`. | [Agent IPC Socket Protocol](/docs/socket-protocol) |
| **F12 DevTools Inspector (`--dev-tools`)** | Live node tree, `Rect`/`Clip` outlines, frame timing metrics (`layoutUs`, `paintUs`, `flushUs`), event categories, and allowlisted model paths. | [DevTools & Diagnostics](/docs/dev-tools) |
| **Headless CLI Checks** | Validate parse, layout, and paint (`--check`) or dump semantic JSON (`--snapshot`) without a controlling terminal. | [CLI Installation & Flags](/docs/install) |
| **Linux Process Sandbox (`--sandbox`)** | Run untrusted standalone Lua scripts under bubblewrap (`bwrap`) without host filesystem, network, or socket access. | [Linux Sandbox](/docs/sandbox) |

## Minimal IPC session example

```sh
lugotui --app examples/workbench/app.lua --socket /tmp/lugo-agent.sock
```

```jsonl
{"method":"snapshot"}
{"method":"message","action":"send","payload":{}}
```

Read the full wire specification and security boundaries in the [Agent IPC Socket Protocol](/docs/socket-protocol).
