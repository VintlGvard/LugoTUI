<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref } from 'vue'
import { withBase } from 'vitepress'
import { compact, preview, version, downloadMB } from '../../orbit.json'
import relay from '../../../../examples/orbit/relay.lua?raw'

const planet = relay.replaceAll('\r\n', '\n').split('view = ')[1].split(',\n}')[0].replaceAll('\n  ', '\n')
const signal = `ui.column {
  ui.slot("log"),
  ui.text { text = "UTF-8" },
  ui.slot("signal", {grow = 1}),
}`
const both = `ui.column {
  ui.slot("planet", {grow = 2}),
  ui.slot("signal", {grow = 1}),
  ui.slot("log"),
}`
const code = ref(planet)
const active = ref(planet)
const frame = ref(preview)
const phase = ref<'preview' | 'loading' | 'live'>('preview')
const live = computed(() => phase.value === 'live')
const loading = computed(() => phase.value === 'loading')
const notice = ref('Run, type a note, then press F2 or tap Signal.')
const log = ref<HTMLInputElement>()
const draft = ref('')
const error = ref('')
const cols = ref(88)
const launchLabel = computed(() => loading.value ? 'Loading…' : live.value ? 'Reload Lua' : 'Run in browser')

function lines(screen: typeof preview) {
  return screen.Colors.map(row => {
    const spans = []
    for (let i = 0; i < row.length; i += 2) spans.push({ color: row[i], text: row[i + 1] })
    return spans
  })
}
const rows = computed(() => lines(frame.value))
const small = lines(compact)
const terminalLabel = computed(() => {
  const text = frame.value.Colors.map(row => row.filter((_, i) => i % 2).join('').trim())
  const bytes = text.find(line => /^[A-F0-9]{2}( [A-F0-9]{2})*$/.test(line))
  const scene = active.value.includes('"planet"') ? 'Ringed planet.' : ''
  const signal = active.value.includes('"signal"') ? `UTF-8 bytes: ${bytes || 'empty'}.` : ''
  return `Go terminal, ${cols.value} columns. ${scene} ${signal} Flight log: ${frame.value.Draft || 'empty'}`
})

let worker: Worker | undefined
let timer: number
let pending: { op: string, value: string | number } | undefined
let queue: NonNullable<typeof pending>[] = []

function stop(reason = '') {
  window.clearTimeout(timer)
  window.removeEventListener('resize', fit)
  worker?.terminate()
  worker = undefined
  pending = undefined
  queue = []
  phase.value = 'preview'
  cols.value = 88
  frame.value = preview
  active.value = planet
  draft.value = ''
  error.value = reason
  notice.value = 'Stopped. Run again to start a fresh session.'
}
onUnmounted(() => stop())

function fail() {
  stop('Runtime unavailable. Retry with Run or use the local example below.')
}

function send() {
  if (pending || !worker || !queue.length) return
  pending = queue.shift()
  timer = window.setTimeout(fail, 2500)
  worker.postMessage(pending)
}

function request(op: string, value: string | number) {
  if (queue.at(-1)?.op === op) queue.pop()
  if (queue.length >= 16) return fail()
  queue.push({ op, value })
  send()
}

function fit() {
  const width = window.innerWidth
  const size = width < 1100 ? 40 : 88
  if (size !== cols.value) {
    cols.value = size
    request('resize', size)
  }
}

function receive({ data }: MessageEvent) {
  window.clearTimeout(timer)
  if (data === 'failed') return fail()
  if (data === 'ready') return request('start', planet)
  if (!pending) return fail()
  const { op, value } = pending
  pending = undefined
  if (op === 'start') {
    window.addEventListener('resize', fit)
    fit()
    if (pending) return
  }
  frame.value = data
  if (!queue.some(item => item.op === 'input')) draft.value = data.Draft
  if (loading.value) {
    phase.value = 'live'
    if (code.value !== planet) request('reload', code.value)
    else focusLog('Type a note. Press F2 or tap Signal to see its bytes.')
  } else if (data.Error) {
    error.value = data.Error
    if (op === 'reload' && data.Error.includes('unknown slot')) focusLog('')
  } else if (op === 'reload') {
    active.value = String(value)
    error.value = ''
    focusLog(active.value.includes('"signal"')
      ? 'Keep typing. Go draws each UTF-8 byte in the log.'
      : 'Layout reloaded. Keep typing or press F2.')
  }
  send()
}

function focusLog(message: string) {
  notice.value = message
  nextTick(() => log.value?.focus({ preventScroll: true }))
}

function run(view = code.value) {
  if (loading.value) return
  code.value = view
  error.value = ''
  if (live.value) return request('reload', view)
  phase.value = 'loading'
  notice.value = 'Loading the Go runtime…'
  try {
    worker = new Worker(withBase(`/vendor/orbit-worker.js?v=${version}`))
    worker.onerror = fail
    worker.onmessage = receive
    timer = window.setTimeout(fail, 50000)
  } catch {
    fail()
  }
}

function restore() {
  code.value = active.value
  error.value = ''
  focusLog('Working layout restored. Keep typing.')
}

function reset() {
  stop()
  code.value = planet
  run()
}

function breakLayout() {
  const canvas = /ui\.slot\s*\(\s*"(planet|signal)"/
  const source = canvas.test(active.value) ? active.value : planet
  run(source.replace(canvas, 'ui.slot("missing"'))
}
</script>

<template>
  <section id="orbit" class="orbit" aria-label="Orbit, interactive Go and Lua terminal">
    <div class="mast">
      <h1>LugoTUI</h1>
      <p>Build terminal UIs in Go. <br>Reload Lua without losing focus.</p>
      <a class="start" :href="withBase('/quickstart.html')">Quickstart</a>
    </div>
    <div class="deck">
      <div class="editor">
        <label for="view">relay.lua <span>Editable view</span></label>
        <div class="sheet">
          <textarea id="view" v-model="code" spellcheck="false" autocapitalize="off" autocomplete="off"
            maxlength="512" @input="live && (error = '')" aria-describedby="grammar" @keydown.ctrl.enter.prevent="run()"></textarea>
          <div class="syntax" aria-hidden="true"><span v-for="(token, i) in code.split(/(&quot;[^&quot;]*&quot;|ui\.\w+)/g)"
            :key="i" :class="{ literal: token.startsWith('&quot;'), method: token.startsWith('ui.') }">{{ token }}</span></div>
        </div>
        <div class="controls">
          <button class="launch" :disabled="loading" @click="run()">{{ launchLabel }}</button>
          <span v-if="!live">Go/WASM ({{ downloadMB }} MB)</span>
          <template v-else>
            <button v-if="code !== active" @click="restore">Restore layout</button>
            <button v-else @click="reset">Reset</button>
            <button @click="stop()">Stop</button>
          </template>
          <button v-if="loading" @click="stop()">Cancel</button>
        </div>
      </div>
      <div class="viewport">
        <div v-if="!live" class="display compact" role="img" aria-label="Go terminal showing Saturn and an empty flight log.">
          <div v-for="(row, y) in small" :key="y" class="line" aria-hidden="true"><span
            v-for="(part, x) in row" :key="x" :style="{ color: part.color }">{{ part.text }}</span></div>
        </div>
        <div class="display" :class="{ wide: !live }" :style="{ '--rows': rows.length, '--y': frame.Y }">
          <div role="img" :aria-label="terminalLabel">
            <div v-for="(row, y) in rows" :key="y" class="line" aria-hidden="true"><span
              v-for="(part, x) in row" :key="x" :style="{ color: part.color }">{{ part.text }}</span></div>
          </div>
          <input v-if="live" ref="log" v-model="draft" aria-label="Flight log" maxlength="60" placeholder="Type a flight note"
            spellcheck="false" autocomplete="off" @input="request('input', ($event.target as HTMLInputElement).value)"
            @keydown.f2.prevent="run(active === planet ? signal : planet)">
        </div>
      </div>
      <div class="switches" role="group" aria-label="Try a Lua edit">
        <button v-for="(view, label) in { Planet: planet, Signal: signal, Split: both }" :key="label"
          :disabled="loading" :aria-pressed="active === view" @click="run(view)">{{ label }}</button>
        <button :disabled="loading" @click="breakLayout">Break slot</button>
      </div>
      <div class="readout" role="status">
        <strong>{{ live ? `Go focus: ${frame.Focus}` : loading ? 'Starting' : 'Preview' }}</strong>
        <span v-if="live && error">Layout unchanged. Your draft is intact.</span>
        <span v-else-if="live && code !== active">Edited. Press Ctrl+Enter or select Reload Lua.</span>
        <span v-else>{{ error || notice }}</span>
        <details v-if="live && error"><summary>Error details</summary>{{ error }}</details>
      </div>
    </div>
    <div class="trail">
      <details id="grammar">
        <summary>What can I edit?</summary>
        <p>Change a label, move the log or combine planet and signal. Use one ui.column with 2 to 5 children, one log slot, grow from 1 to 3 and plain text up to 36 characters. Ctrl+Enter applies the view.</p>
        <p>Only this subset of Lua runs here (512 bytes). The preview is a build capture. Run loads LugoTUI in a local worker. Stop discards the session.</p>
      </details>
      <a :href="withBase('/examples/README.html#orbit')"><code>go run ./examples/orbit</code></a>
      <a href="https://github.com/VintlGvard/LugoTUI">GitHub</a>
    </div>
  </section>
</template>
