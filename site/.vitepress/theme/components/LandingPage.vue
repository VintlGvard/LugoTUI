<script setup lang="ts">
import { ref } from 'vue'
import { withBase } from 'vitepress'
import overview from '../../../../examples/trace/testdata/overview.golden?raw'
import details from '../../../../examples/trace/testdata/details.golden?raw'
import rejected from '../../../../examples/trace/testdata/rejected.golden?raw'
import host from '../../../../examples/trace/main.go?raw'
import readme from '../../../../README.md?raw'
import harbor from '../../../../docs/assets/gallery/harbor-log.png'
import recording from '../../../../docs/assets/demo.gif'

const frames = [
  { action: 'Original', screen: overview, edit: 'local details = false', result: 'Pilot types a note. Try reloading the chart.' },
  { action: 'Reload Lua', screen: details, edit: 'local details = true', result: 'The chart changes. The Go input keeps focus.' },
  { action: 'Break Lua', screen: rejected, edit: 'error("Bad layout")', result: 'Reload rejected. The breakdown and note survive.' },
]
const frame = ref(frames[0])

function example(language: string) {
  const snippet = readme.split('```' + language + '\n')[1]?.split('```')[0]
  if (!snippet) throw new Error(`Missing README ${language} example`)
  return snippet.trimEnd()
}

const modes = [
  { name: 'Hybrid', file: 'examples/trace/main.go', source: host.trimEnd(), guide: '/docs/hybrid-slots.html', link: 'How slots work',
    text: 'Go provides the input. Lua places it with ui.slot("note"). In a checkout, run the trace and change details to true in trace.lua.',
    command: 'go run ./examples/trace' },
  { name: 'Lua', file: 'app.lua', source: example('lua'), guide: '/docs/lua-apps.html', link: 'Lua layouts and hot reload',
    text: 'Save the file and run it with Go 1.24+. Edit the label while the input has focus. The CLI embeds Lua 5.1.',
    command: 'go run github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0 --app app.lua' },
  { name: 'Go', file: 'main.go', source: example('go'), guide: '/pure-go.html', link: 'Pure Go guide',
    text: 'Save this counter in an empty directory. Press Enter to change the model and render the view again. No Lua or CGO required.',
    command: 'go mod init example.com/counter\ngo get github.com/VintlGvard/LugoTUI@v0.5.0\ngo run .' },
]
const mode = ref(modes[0])
const commands = [
  { name: 'Install the CLI', value: 'go install github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0' },
  { name: 'Add to a Go module', value: 'go get github.com/VintlGvard/LugoTUI@v0.5.0' },
  { name: 'Install the Agent Skill', value: 'npx skills add VintlGvard/LugoTUI --skill lugotui' },
]
const copying = ref(false)
const message = ref('')
const copyingCode = ref(false)
async function copyText(name: string, value: string) {
  copyingCode.value = name === mode.value.file
  copying.value = true
  message.value = ''
  try {
    await navigator.clipboard.writeText(value)
    message.value = `${name} copied`
  } catch {
    message.value = 'Clipboard unavailable. Select and copy the text manually.'
  } finally {
    copying.value = false
  }
}

function panel(screen: string) {
  return screen.trimEnd().split('\n').slice(1, 12).map(row =>
    row.slice(1).split(/([▁-█]+|\++|[A-Za-z0-9][\w /:]*[\w:])/u)
  )
}
</script>

<template>
  <main class="lugo">
    <section class="poster">
      <div class="spread">
        <div>
          <h1>Terminal UIs<br>in Go and Lua</h1>
          <p>Reload a Lua layout without losing focus in a Go widget.</p>
          <div class="actions">
            <a class="start" :href="withBase('/quickstart.html')">Quickstart</a>
            <a href="https://github.com/VintlGvard/LugoTUI">GitHub</a>
          </div>
        </div>
        <figure class="trace">
          <figcaption>Request trace <span>Pilot test replay</span></figcaption>
          <div class="screen" role="img" :aria-label="frame.result + ' Focused note: Check connection pool.'">
            <div v-for="(row, y) in panel(frame.screen)" :key="y" aria-hidden="true"><span
              v-for="(part, x) in row" :key="x" :class="{ data: x % 2, signal: /[▁-█+]/u.test(part), draft: y === 9 && x === 1 }"
            >{{ part }}</span></div>
          </div>
          <code>{{ frame.edit }}</code>
          <div class="actions" role="group" aria-label="Replay a layout change">
            <button v-for="item in frames" :key="item.action" type="button"
              :aria-pressed="item.action === frame.action" @click="frame = item">{{ item.action }}</button>
          </div>
          <p role="status">{{ frame.result }}</p>
        </figure>
      </div>
    </section>
    <section class="spread source">
      <div class="explain">
        <h2>Run the trace</h2>
        <p>Replay frames come from a <a :href="withBase('/examples/README.html#request-trace')">reload test</a> with sample data. Try it locally or start with <a :href="withBase('/pure-go.html')">pure Go</a> or <a :href="withBase('/docs/lua-apps.html')">standalone Lua</a>.</p>
        <div class="actions" role="group" aria-label="Choose a runnable example">
          <button v-for="item in modes" :key="item.name" type="button" :aria-pressed="item.name === mode.name"
            @click="mode = item; message = ''">{{ item.name }}</button>
        </div>
        <p>{{ mode.text }}</p>
        <pre>{{ mode.command }}</pre>
        <a :href="withBase(mode.guide)">{{ mode.link }}</a>
      </div>
      <div class="listing">
        <div class="row">
          <span>{{ mode.file }}</span>
          <button type="button" :disabled="copying" @click="copyText(mode.file, mode.source)">Copy code</button>
        </div>
        <pre>{{ mode.source }}</pre>
        <p role="status">{{ copyingCode ? message : '' }}</p>
      </div>
    </section>
    <section class="spread journal">
      <a :href="withBase('/examples/reference/README.html')">
        <img :src="harbor" width="1200" height="720" loading="lazy"
          alt="Open Harbor Log: streamed Markdown and a revision diff above the composer">
      </a>
      <div class="explain">
        <h2>Inside Harbor Log</h2>
        <p>Stream a journal entry beside a code diff, resize the split, then open a dialog over your draft. Run the same workspace in Go or mount it inside a Lua frame.</p>
        <pre>go run ./examples/reference -hybrid</pre>
        <div class="actions">
          <a :href="recording">Watch the recording</a>
          <a :href="withBase('/docs/widget-gallery.html')">Widget gallery</a>
        </div>
        <p>For just the streaming composer, try the <a :href="withBase('/examples/ai_chat/README.html')">offline chat example</a>.</p>
      </div>
    </section>
    <section class="spread tools">
      <div class="explain">
        <h2>Check focus with Pilot</h2>
        <p>Send keystrokes with <a :href="withBase('/docs/architecture.html')">Pilot</a>. See which <a :href="withBase('/docs/widgets.html')">widget</a> owns focus in <a :href="withBase('/docs/dev-tools.html')">DevTools</a>, or give a <a :href="withBase('/ai-agents.html')">coding agent</a> a JSON snapshot of the view.</p>
        <div class="actions">
          <a :href="withBase('/docs/comparison.html')">Compare frameworks</a>
          <a :href="withBase('/docs/benchmarks.html')">Benchmarks</a>
        </div>
      </div>
      <div class="commands">
        <div v-for="command in commands" :key="command.name">
          <div class="row">
            <h3>{{ command.name }}</h3>
            <button type="button" :aria-label="`Copy: ${command.name}`" :disabled="copying"
              @click="copyText(command.name, command.value)">Copy</button>
          </div>
          <pre>{{ command.value }}</pre>
        </div>
        <p role="status">{{ copyingCode ? '' : message }}</p>
      </div>
    </section>
  </main>
</template>
