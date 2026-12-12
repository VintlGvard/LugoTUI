<script setup lang="ts">
import { ref } from 'vue'
import { withBase } from 'vitepress'
import harborLogImg from '../../../../docs/assets/gallery/harbor-log.png'
import aiChatImg from '../../../../docs/assets/gallery/ai-chat.png'
import widgetsCollectionsImg from '../../../../docs/assets/gallery/widgets-collections.png'
import reactiveSlotImg from '../../../../docs/assets/gallery/reactive-slot.png'
import devtoolsInspectorImg from '../../../../docs/assets/gallery/devtools-inspector.png'
import demoGifImg from '../../../../docs/assets/demo.gif'

type ModeId = 'go' | 'lua' | 'hybrid'

interface ModeTab {
  id: ModeId
  label: string
  filename: string
  summaryTitle: string
  summaryText: string
  docHref: string
  docLabel: string
  imageSrc: string
  imageAlt: string
  rawCode: string
  lines: Array<Array<{ text: string; cls?: string }>>
}

const activeMode = ref<ModeId>('go')
const copiedKey = ref<string>('')
const copyStatus = ref<string>('')

const installCliCmd = 'go install github.com/VintlGvard/LugoTUI/cmd/lugotui@latest'
const installLibCmd = 'go get github.com/VintlGvard/LugoTUI@latest'
const installSkillCmd = 'npx skills add VintlGvard/LugoTUI'

const modes: ModeTab[] = [
  {
    id: 'go',
    label: 'Pure Go',
    filename: 'main.go',
    summaryTitle: 'Fluent type-safe view tree derived from state',
    summaryText:
      'Build declarative panels, inputs, and buttons inside WithViewFunc with zero CGO. Invalid updates reject cleanly and retain the previous valid UI.',
    docHref: '/pure-go.html',
    docLabel: 'Read Pure Go guide',
    imageSrc: aiChatImg,
    imageAlt: 'Pure Go reactive AI Chat example showing MarkdownStream and highlighted Go code',
    rawCode: `err := lugo.QuickViewFunc(func(rt *lugo.Runtime) *lugo.Node {
\treturn lugo.Column(
\t\tlugo.Panel("Service Monitor",
\t\t\tlugo.Textf("Polls: %d", rt.Int("polls")).Bold(true),
\t\t\tlugo.Input("query").Placeholder("Filter services..."),
\t\t\tlugo.Row(
\t\t\t\tlugo.Button("Refresh").OnClickErr(func() error {
\t\t\t\t\treturn rt.AddInt("polls", 1)
\t\t\t\t}),
\t\t\t\tlugo.Button("Quit").Plain().OnClickErr(rt.Quit),
\t\t\t).Gap(1),
\t\t).Padding(1).Gap(1),
\t).Padding(1)
}, nil, lugo.WithState("polls", 1))`,
    lines: [
      [{ text: 'err := lugo.', cls: '' }, { text: 'QuickViewFunc', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }, { text: 'func', cls: 'lugo-syn-kw' }, { text: '(rt *lugo.Runtime) *lugo.Node {', cls: '' }],
      [{ text: '  ', cls: '' }, { text: 'return', cls: 'lugo-syn-kw' }, { text: ' lugo.', cls: '' }, { text: 'Column', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }],
      [{ text: '    lugo.', cls: '' }, { text: 'Panel', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }, { text: '"Service Monitor"', cls: 'lugo-syn-str' }, { text: ',', cls: '' }],
      [{ text: '      lugo.', cls: '' }, { text: 'Textf', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }, { text: '"Polls: %d"', cls: 'lugo-syn-str' }, { text: ', rt.Int(', cls: '' }, { text: '"polls"', cls: 'lugo-syn-str' }, { text: ')).Bold(', cls: '' }, { text: 'true', cls: 'lugo-syn-num' }, { text: '),', cls: '' }],
      [{ text: '      lugo.', cls: '' }, { text: 'Input', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }, { text: '"query"', cls: 'lugo-syn-str' }, { text: ').Placeholder(', cls: '' }, { text: '"Filter..."', cls: 'lugo-syn-str' }, { text: '),', cls: '' }],
      [{ text: '      lugo.', cls: '' }, { text: 'Row', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }],
      [{ text: '        lugo.', cls: '' }, { text: 'Button', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }, { text: '"Refresh"', cls: 'lugo-syn-str' }, { text: ').OnClickErr(', cls: '' }, { text: 'func', cls: 'lugo-syn-kw' }, { text: '() error {', cls: '' }],
      [{ text: '          ', cls: '' }, { text: 'return', cls: 'lugo-syn-kw' }, { text: ' rt.AddInt(', cls: '' }, { text: '"polls"', cls: 'lugo-syn-str' }, { text: ', ', cls: '' }, { text: '1', cls: 'lugo-syn-num' }, { text: ')', cls: '' }],
      [{ text: '        }),', cls: '' }],
      [{ text: '        lugo.', cls: '' }, { text: 'Button', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }, { text: '"Quit"', cls: 'lugo-syn-str' }, { text: ').Plain().OnClickErr(rt.Quit),', cls: '' }],
      [{ text: '      ).Gap(', cls: '' }, { text: '1', cls: 'lugo-syn-num' }, { text: '),', cls: '' }],
      [{ text: '    ).Padding(', cls: '' }, { text: '1', cls: 'lugo-syn-num' }, { text: ').Gap(', cls: '' }, { text: '1', cls: 'lugo-syn-num' }, { text: '),', cls: '' }],
      [{ text: '  ).Padding(', cls: '' }, { text: '1', cls: 'lugo-syn-num' }, { text: ')', cls: '' }],
      [{ text: '}, nil, lugo.', cls: '' }, { text: 'WithState', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }, { text: '"polls"', cls: 'lugo-syn-str' }, { text: ', ', cls: '' }, { text: '1', cls: 'lugo-syn-num' }, { text: '))', cls: '' }],
    ],
  },
  {
    id: 'lua',
    label: 'Reactive Lua',
    filename: 'app.lua',
    summaryTitle: 'Hot-reloadable Lua layout with memoized subtrees',
    summaryText:
      'Edit multi-file Lua modules in place and reload in ~150 ms. Compatible input, scroll, and focus state survives every valid reload.',
    docHref: '/docs/lua-apps.html',
    docLabel: 'Explore Lua applications',
    imageSrc: widgetsCollectionsImg,
    imageAlt: 'LugoTUI Lua catalog showing Table, TreeView, Select, and tabbed collections',
    rawCode: `local ui = require("ui")

return {
  render = function(state)
    local width = ui.viewport_size()
    return ui.column {
      id = "app", padding = 1, gap = 1,
      ui.memo("heading." .. width, function()
        return ui.text { id = "heading", text = "Draft " .. width }
      end),
      ui.text { id = "status", text = tostring(state.status or "Ready") },
    }
  end,
}`,
    lines: [
      [{ text: 'local ', cls: 'lugo-syn-kw' }, { text: 'ui = ', cls: '' }, { text: 'require', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }, { text: '"ui"', cls: 'lugo-syn-str' }, { text: ')', cls: '' }],
      [{ text: '', cls: '' }],
      [{ text: 'return ', cls: 'lugo-syn-kw' }, { text: '{', cls: '' }],
      [{ text: '  render = ', cls: '' }, { text: 'function', cls: 'lugo-syn-kw' }, { text: '(state)', cls: '' }],
      [{ text: '    local ', cls: 'lugo-syn-kw' }, { text: 'width = ui.', cls: '' }, { text: 'viewport_size', cls: 'lugo-syn-fn' }, { text: '()', cls: '' }],
      [{ text: '    return ', cls: 'lugo-syn-kw' }, { text: 'ui.', cls: '' }, { text: 'column', cls: 'lugo-syn-fn' }, { text: ' {', cls: '' }],
      [{ text: '      id = ', cls: '' }, { text: '"app"', cls: 'lugo-syn-str' }, { text: ', padding = ', cls: '' }, { text: '1', cls: 'lugo-syn-num' }, { text: ', gap = ', cls: '' }, { text: '1', cls: 'lugo-syn-num' }, { text: ',', cls: '' }],
      [{ text: '      ui.', cls: '' }, { text: 'memo', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }, { text: '"heading."', cls: 'lugo-syn-str' }, { text: ' .. width, ', cls: '' }, { text: 'function', cls: 'lugo-syn-kw' }, { text: '()', cls: '' }],
      [{ text: '        return ', cls: 'lugo-syn-kw' }, { text: 'ui.', cls: 'lugo-syn-fn' }, { text: 'text', cls: 'lugo-syn-fn' }, { text: ' { id = ', cls: '' }, { text: '"heading"', cls: 'lugo-syn-str' }, { text: ', text = ', cls: '' }, { text: '"Draft "', cls: 'lugo-syn-str' }, { text: ' .. width }', cls: '' }],
      [{ text: '      ', cls: '' }, { text: 'end', cls: 'lugo-syn-kw' }, { text: '),', cls: '' }],
      [{ text: '      ui.', cls: '' }, { text: 'text', cls: 'lugo-syn-fn' }, { text: ' { id = ', cls: '' }, { text: '"status"', cls: 'lugo-syn-str' }, { text: ', text = tostring(state.status or ', cls: '' }, { text: '"Ready"', cls: 'lugo-syn-str' }, { text: ') },', cls: '' }],
      [{ text: '    }', cls: '' }],
      [{ text: '  ', cls: '' }, { text: 'end', cls: 'lugo-syn-kw' }, { text: ',', cls: '' }],
      [{ text: '}', cls: '' }],
    ],
  },
  {
    id: 'hybrid',
    label: 'Hybrid Slot',
    filename: 'hybrid_slot/main.go',
    summaryTitle: 'Native Go controls inside hot-reloadable Lua layout',
    summaryText:
      'Keep layout composition in Lua while hosting compiled Go widgets or Canvas surfaces inside ui.slot boundaries within one transactional tree.',
    docHref: '/docs/hybrid-slots.html',
    docLabel: 'Read Hybrid Go/Lua guide',
    imageSrc: reactiveSlotImg,
    imageAlt: 'Hybrid Go and Lua reactive application keeping state intact inside a Go editor slot',
    rawCode: `const source = \`return {
  view = ui.column {
    padding = 1, gap = 1,
    ui.text { text = "Lua layout, Go controls" },
    ui.text { bind = "status" },
    ui.slot("editor", { width = 32 }),
  }
}\`

err := lugo.RunSource(source,
\tlugo.WithState("status", "Ready"),
\tlugo.WithSlot("editor", func(rt *lugo.Runtime) *lugo.Node {
\t\treturn lugo.Column(
\t\t\tlugo.Input("name", "Type your name").SetID("name"),
\t\t\tlugo.Button("Greet").SetID("greet").OnClickErr(func() error {
\t\t\t\treturn rt.Set("status", "Hello, " + rt.String("name") + "!")
\t\t\t}),
\t\t)
\t}),
)`,
    lines: [
      [{ text: 'const ', cls: 'lugo-syn-kw' }, { text: 'source = `', cls: '' }, { text: 'return {', cls: 'lugo-syn-str' }],
      [{ text: '  view = ui.column {', cls: 'lugo-syn-str' }],
      [{ text: '    padding = 1, gap = 1,', cls: 'lugo-syn-str' }],
      [{ text: '    ui.text { text = "Lua layout, Go controls" },', cls: 'lugo-syn-str' }],
      [{ text: '    ui.text { bind = "status" },', cls: 'lugo-syn-str' }],
      [{ text: '    ui.slot("editor", { width = 32 }),', cls: 'lugo-syn-str' }],
      [{ text: '  }', cls: 'lugo-syn-str' }],
      [{ text: '}`', cls: '' }],
      [{ text: '', cls: '' }],
      [{ text: 'err := lugo.', cls: '' }, { text: 'RunSource', cls: 'lugo-syn-fn' }, { text: '(source,', cls: '' }],
      [{ text: '  lugo.', cls: '' }, { text: 'WithState', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }, { text: '"status"', cls: 'lugo-syn-str' }, { text: ', ', cls: '' }, { text: '"Ready"', cls: 'lugo-syn-str' }, { text: '),', cls: '' }],
      [{ text: '  lugo.', cls: '' }, { text: 'WithSlot', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }, { text: '"editor"', cls: 'lugo-syn-str' }, { text: ', ', cls: '' }, { text: 'func', cls: 'lugo-syn-kw' }, { text: '(rt *lugo.Runtime) *lugo.Node {', cls: '' }],
      [{ text: '    ', cls: '' }, { text: 'return', cls: 'lugo-syn-kw' }, { text: ' lugo.', cls: '' }, { text: 'Column', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }],
      [{ text: '      lugo.', cls: '' }, { text: 'Input', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }, { text: '"name"', cls: 'lugo-syn-str' }, { text: ', ', cls: '' }, { text: '"Type name"', cls: 'lugo-syn-str' }, { text: '),', cls: '' }],
      [{ text: '      lugo.', cls: '' }, { text: 'Button', cls: 'lugo-syn-fn' }, { text: '(', cls: '' }, { text: '"Greet"', cls: 'lugo-syn-str' }, { text: ').OnClickErr(', cls: '' }, { text: 'func', cls: 'lugo-syn-kw' }, { text: '() error {', cls: '' }],
      [{ text: '        ', cls: '' }, { text: 'return', cls: 'lugo-syn-kw' }, { text: ' rt.Set(', cls: '' }, { text: '"status"', cls: 'lugo-syn-str' }, { text: ', ', cls: '' }, { text: '"Hi "', cls: 'lugo-syn-str' }, { text: '+rt.String(', cls: '' }, { text: '"name"', cls: 'lugo-syn-str' }, { text: '))', cls: '' }],
      [{ text: '      }),', cls: '' }],
      [{ text: '    )', cls: '' }],
      [{ text: '  }),', cls: '' }],
      [{ text: ')', cls: '' }],
    ],
  },
]

function selectMode(id: ModeId) {
  activeMode.value = id
}

function activeSnippet(): string {
  return modes.find((m) => m.id === activeMode.value)?.rawCode || ''
}

function handleTabKeydown(event: KeyboardEvent, index: number) {
  let nextIndex = index
  if (event.key === 'ArrowRight') {
    nextIndex = (index + 1) % modes.length
  } else if (event.key === 'ArrowLeft') {
    nextIndex = (index - 1 + modes.length) % modes.length
  } else if (event.key === 'Home') {
    nextIndex = 0
  } else if (event.key === 'End') {
    nextIndex = modes.length - 1
  } else {
    return
  }
  event.preventDefault()
  const nextTab = modes[nextIndex]
  activeMode.value = nextTab.id
  const el = document.getElementById(`mode-tab-${nextTab.id}`)
  el?.focus()
}

async function copyText(key: string, value: string) {
  if (typeof navigator === 'undefined' || !navigator.clipboard) {
    return
  }
  try {
    await navigator.clipboard.writeText(value)
    copiedKey.value = key
    copyStatus.value = `Copied ${key} command`
    window.setTimeout(() => {
      if (copiedKey.value === key) {
        copiedKey.value = ''
      }
    }, 1800)
  } catch {
    copyStatus.value = 'Clipboard unavailable'
  }
}
</script>

<template>
  <div class="lugo-landing">
    <span class="visually-hidden" aria-live="polite">{{ copyStatus }}</span>

    <section class="lugo-hero-section">
      <div class="lugo-shell lugo-hero-grid">
        <div class="lugo-hero-copy">
          <div class="lugo-meta-line" aria-label="Runtime specifications">
            <span>v0.5.0</span>
            <span>Go 1.24+ &amp; Lua 5.1</span>
            <span>Zero CGO</span>
            <span>MPL-2.0</span>
          </div>

          <h1 class="lugo-hero-title">Terminal UIs for Go and Lua.</h1>

          <p class="lugo-hero-lead">
            Reactive views, 150 ms Lua hot reload, and zero-CGO terminal rendering.
          </p>

          <div class="lugo-actions">
            <a class="lugo-btn lugo-btn-primary" :href="withBase('/quickstart.html')">Quickstart</a>
            <a class="lugo-btn lugo-btn-secondary" :href="withBase('/docs/widget-gallery.html')">Widget Gallery</a>
            <a
              class="lugo-btn lugo-btn-quiet"
              href="https://github.com/VintlGvard/LugoTUI"
              target="_blank"
              rel="noopener noreferrer"
            >GitHub</a>
          </div>

          <div class="lugo-cmd-bar">
            <div class="lugo-cmd-scroll">
              <code class="lugo-cmd-code">{{ installLibCmd }}</code>
            </div>
            <button
              type="button"
              class="lugo-copy-btn"
              aria-label="Copy Go module command"
              @click="copyText('cli', installLibCmd)"
            >
              <span v-if="copiedKey === 'cli'">Copied</span>
              <span v-else>Copy</span>
            </button>
          </div>
        </div>

        <figure class="lugo-hero-stage">
          <div class="lugo-capture-box">
            <img
              :src="harborLogImg"
              alt="Harbor Log application built with LugoTUI showing MarkdownStream, DiffView, Select, and toast alerts"
              width="1200"
              height="720"
              fetchpriority="high"
            />
          </div>
          <figcaption class="lugo-capture-caption">
            Harbor Log reference workspace running hybrid Go actions, MarkdownStream, and DiffView inside one frame.
          </figcaption>
        </figure>
      </div>
    </section>

    <section class="lugo-band lugo-band-alt">
      <div class="lugo-shell">
        <div class="lugo-band-head">
          <h2 class="lugo-section-title">One runtime, three authoring options</h2>
          <p class="lugo-section-note">
            Write type-safe Go trees, iterate with 150 ms Lua hot reload, or embed compiled Go widgets inside Lua layouts.
          </p>
        </div>

        <div class="lugo-mode-shell">
          <div class="lugo-tablist-row">
            <div class="lugo-tablist" role="tablist" aria-label="LugoTUI authoring modes">
              <button
                v-for="(mode, idx) in modes"
                :id="`mode-tab-${mode.id}`"
                :key="mode.id"
                type="button"
                role="tab"
                class="lugo-tab"
                :aria-selected="activeMode === mode.id ? 'true' : 'false'"
                :tabindex="activeMode === mode.id ? 0 : -1"
                @click="selectMode(mode.id)"
                @keydown="handleTabKeydown($event, idx)"
              >
                {{ mode.label }}
              </button>
            </div>
          </div>

          <div
            v-for="mode in modes"
            :key="mode.id"
            role="tabpanel"
            :aria-labelledby="`mode-tab-${mode.id}`"
            :hidden="activeMode !== mode.id"
          >
            <div class="lugo-tabpanel-grid">
              <div class="lugo-code-pane">
                <div class="lugo-code-head">
                  <span>{{ mode.filename }}</span>
                  <button
                    type="button"
                    class="lugo-code-copy"
                    aria-label="Copy active code snippet"
                    @click="copyText('snippet', activeSnippet())"
                  >
                    <span v-if="copiedKey === 'snippet'">Copied</span>
                    <span v-else>Copy code</span>
                  </button>
                </div>
                <pre class="lugo-code-pre"><code><template v-for="(tokens, lineIdx) in mode.lines" :key="lineIdx"><span v-for="(tok, tokIdx) in tokens" :key="tokIdx" :class="tok.cls">{{ tok.text }}</span>{{ '\n' }}</template></code></pre>
              </div>

              <div class="lugo-preview-pane">
                <div class="lugo-preview-meta">
                  <h3 class="lugo-preview-title">{{ mode.summaryTitle }}</h3>
                  <p class="lugo-preview-desc">{{ mode.summaryText }}</p>
                </div>
                <div class="lugo-capture-box">
                  <img
                    :src="mode.imageSrc"
                    :alt="mode.imageAlt"
                    width="1200"
                    height="720"
                    loading="lazy"
                  />
                </div>
                <a class="lugo-inline-link" :href="withBase(mode.docHref)">{{ mode.docLabel }}</a>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <section class="lugo-band">
      <div class="lugo-shell">
        <div class="lugo-band-head">
          <h2 class="lugo-section-title">Captured from live terminal apps</h2>
          <p class="lugo-section-note">
            Every screenshot and recording comes directly from compiled LugoTUI examples running in a terminal.
          </p>
        </div>

        <div class="lugo-showcase-grid">
          <figure class="lugo-hero-stage">
            <div class="lugo-capture-box">
              <img
                :src="demoGifImg"
                alt="LugoTUI v0.5.0 terminal walkthrough of Harbor Log, Offline AI Chat, Reactive Lua, and DevTools"
                width="1200"
                height="720"
                loading="lazy"
                decoding="async"
              />
            </div>
            <figcaption class="lugo-capture-caption">
              Recorded terminal session: Harbor Log replay, Offline AI Chat streaming, reactive Go/Lua slots, and F12 DevTools.
            </figcaption>
          </figure>

          <div class="lugo-side-stack">
            <a class="lugo-capture-card" :href="withBase('/examples/ai_chat/README.html')">
              <div class="lugo-capture-box">
                <img
                  :src="aiChatImg"
                  alt="Offline AI Chat example running with simulated streaming Markdown and Go highlighting"
                  width="1200"
                  height="720"
                  loading="lazy"
                />
              </div>
              <span class="lugo-capture-title">Offline AI Chat example</span>
              <span class="lugo-capture-sub">
                Reactive WithViewFunc, MarkdownStream, fenced code blocks, and SubmitOnEnter with zero network calls.
              </span>
            </a>

            <a class="lugo-capture-card" :href="withBase('/docs/dev-tools.html')">
              <div class="lugo-capture-box">
                <img
                  :src="devtoolsInspectorImg"
                  alt="Built-in F12 DevTools inspector displaying the committed node tree, bounds, and frame timings"
                  width="1200"
                  height="720"
                  loading="lazy"
                />
              </div>
              <span class="lugo-capture-title">Opt-in F12 DevTools</span>
              <span class="lugo-capture-sub">
                Inspect live committed nodes, clip rects, focus ownership, and frame timings inside the running terminal.
              </span>
            </a>
          </div>
        </div>
      </div>
    </section>

    <section class="lugo-band lugo-band-alt">
      <div class="lugo-shell">
        <div class="lugo-band-head">
          <h2 class="lugo-section-title">What ships in core</h2>
          <p class="lugo-section-note">
            Built cleanly on top of tcell with transactional commits between layout, state, and external agents.
          </p>
        </div>

        <div class="lugo-ledger-grid">
          <article class="lugo-ledger-row">
            <h3>Flexbox, Grid, and document widgets</h3>
            <p>
              Ships Flexbox with wrap, 12-track Grid, Split panes, Tabs, overlays, Dialog stack, VirtualList, MarkdownStream, CodeBlock, DiffView, and Canvas.
            </p>
            <a class="lugo-inline-link" :href="withBase('/docs/widgets.html')">Read Widgets Contract</a>
          </article>

          <article class="lugo-ledger-row">
            <h3>Transactional hot reload and rollback</h3>
            <p>
              Watch multi-file Lua module graphs in ~150 ms, preserve compatible focus and scroll state across edits, and roll back invalid trees atomically.
            </p>
            <a class="lugo-inline-link" :href="withBase('/docs/lua-apps.html')">Read Lua Hot Reload</a>
          </article>

          <article class="lugo-ledger-row">
            <h3>AI-agent JSON Lines IPC and sandbox</h3>
            <p>
              Connect local coding agents over a UNIX socket (--socket) for semantic snapshots and actions, or isolate untrusted Lua in bubblewrap.
            </p>
            <a class="lugo-inline-link" :href="withBase('/ai-agents.html')">Read AI Agents Guide</a>
          </article>

          <article class="lugo-ledger-row">
            <h3>Deterministic tuitest.Pilot harness</h3>
            <p>
              Drive real key chords, paste, mouse events, resizes, and virtual timers in memory, and verify layouts headlessly in CI via --check.
            </p>
            <a class="lugo-inline-link" :href="withBase('/docs/architecture.html')">Read Architecture</a>
          </article>
        </div>
      </div>
    </section>

    <section class="lugo-band">
      <div class="lugo-shell lugo-bench-layout">
        <div>
          <div class="lugo-band-head">
            <h2 class="lugo-section-title">Audited v0.5.0 footprint</h2>
            <p class="lugo-section-note">
              Measured on release builds and Go benchmark suites. Hardware notes and exact commands live in Benchmarks.
            </p>
          </div>

          <div class="lugo-stat-list">
            <div class="lugo-stat-item">
              <span class="lugo-stat-num num">8.04 MiB</span>
              <span class="lugo-stat-label">Stripped Linux/amd64 CLI binary</span>
            </div>
            <div class="lugo-stat-item">
              <span class="lugo-stat-num num">15.91 MiB</span>
              <span class="lugo-stat-label">Peak idle PTY RSS across all modes</span>
            </div>
            <div class="lugo-stat-item">
              <span class="lugo-stat-num num">0.124 ms</span>
              <span class="lugo-stat-label">5,000-line RichView render pass</span>
            </div>
            <div class="lugo-stat-item">
              <span class="lugo-stat-num num">0.611 ms</span>
              <span class="lugo-stat-label">4,000-leaf sparse node patch</span>
            </div>
            <div class="lugo-stat-item">
              <span class="lugo-stat-num num">0 allocs</span>
              <span class="lugo-stat-label">Direct ASCII Print frame render</span>
            </div>
            <div class="lugo-stat-item">
              <span class="lugo-stat-num num">150 ms</span>
              <span class="lugo-stat-label">Default Lua module reload interval</span>
            </div>
          </div>
        </div>

        <aside class="lugo-compare-panel">
          <h3>How LugoTUI compares</h3>
          <p class="lugo-section-note">
            Objective comparison against Bubble Tea v2, OpenTUI, and tview across runtime architecture, hot reload, overlays, IPC, and testing.
          </p>
          <ul class="lugo-compare-list">
            <li>Single runtime combining Go View DSL and embedded Lua 5.1</li>
            <li>Built-in schema validation with atomic rollback on tree errors</li>
            <li>Native JSON Lines IPC protocol and opt-in terminal F12 DevTools</li>
          </ul>
          <div class="lugo-actions">
            <a class="lugo-btn lugo-btn-secondary" :href="withBase('/docs/comparison.html')">Read Comparison</a>
            <a class="lugo-btn lugo-btn-quiet" :href="withBase('/docs/benchmarks.html')">All Benchmarks</a>
          </div>
        </aside>
      </div>
    </section>

    <section class="lugo-install-band">
      <div class="lugo-shell">
        <div class="lugo-band-head">
          <h2 class="lugo-section-title">Start in two minutes</h2>
          <a class="lugo-btn lugo-btn-primary" :href="withBase('/quickstart.html')">Open Quickstart</a>
        </div>

        <div class="lugo-install-grid">
          <div class="lugo-install-track">
            <span class="lugo-install-label">Standalone CLI</span>
            <div class="lugo-cmd-bar">
              <div class="lugo-cmd-scroll">
                <code class="lugo-cmd-code">{{ installCliCmd }}</code>
              </div>
              <button
                type="button"
                class="lugo-copy-btn"
                aria-label="Copy CLI command"
                @click="copyText('cli-footer', installCliCmd)"
              >
                <span v-if="copiedKey === 'cli-footer'">Copied</span>
                <span v-else>Copy</span>
              </button>
            </div>
          </div>

          <div class="lugo-install-track">
            <span class="lugo-install-label">Go Library</span>
            <div class="lugo-cmd-bar">
              <div class="lugo-cmd-scroll">
                <code class="lugo-cmd-code">{{ installLibCmd }}</code>
              </div>
              <button
                type="button"
                class="lugo-copy-btn"
                aria-label="Copy Go module command"
                @click="copyText('lib-footer', installLibCmd)"
              >
                <span v-if="copiedKey === 'lib-footer'">Copied</span>
                <span v-else>Copy</span>
              </button>
            </div>
          </div>

          <div class="lugo-install-track">
            <span class="lugo-install-label">Agent Skill</span>
            <div class="lugo-cmd-bar">
              <div class="lugo-cmd-scroll">
                <code class="lugo-cmd-code">{{ installSkillCmd }}</code>
              </div>
              <button
                type="button"
                class="lugo-copy-btn"
                aria-label="Copy Agent Skill command"
                @click="copyText('skill-footer', installSkillCmd)"
              >
                <span v-if="copiedKey === 'skill-footer'">Copied</span>
                <span v-else>Copy</span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
