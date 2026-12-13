import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { mkdirSync, readFileSync, renameSync, rmSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { gzipSync } from 'node:zlib'

function publish(file, bytes) {
  writeFileSync(file + '.tmp', bytes)
  renameSync(file + '.tmp', file)
}

const goRoot = execFileSync('go', ['env', 'GOROOT'], { encoding: 'utf8' }).trim()
const bridge = readFileSync(join(goRoot, 'lib/wasm/wasm_exec.js'), 'utf8')
const worker = bridge + '\n' + readFileSync('orbit/worker.js', 'utf8')
const target = `.vitepress/orbit-${process.pid}.wasm`
let bytes
try {
  execFileSync('go', ['build', '-trimpath', '-ldflags=-s -w', '-o', target, './orbit'], {
    env: { ...process.env, GOOS: 'js', GOARCH: 'wasm' },
  })
  bytes = readFileSync(target)
} finally {
  rmSync(target, { force: true })
}
const version = createHash('sha256').update(bytes).update(worker).digest('hex').slice(0, 12)
const frames = JSON.parse(execFileSync('go', ['run', './orbit'], { encoding: 'utf8' }))
mkdirSync('public/vendor', { recursive: true })
const compressed = gzipSync(bytes, { level: 9 })
publish('public/vendor/orbit.bin', compressed)
publish('public/vendor/orbit-worker.js', worker)
publish('.vitepress/orbit.json', JSON.stringify({ ...frames, version, downloadMB: (compressed.length / 1e6).toFixed(1) }))
