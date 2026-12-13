async function boot() {
  const url = new URL('orbit.bin', self.location.href)
  url.search = self.location.search
  const response = await fetch(url, { signal: AbortSignal.timeout(45000) })
  if (!response.ok) throw new Error('Download failed')
  const stream = response.body.pipeThrough(new DecompressionStream('gzip'))
  const go = new Go()
  const { instance } = await WebAssembly.instantiate(await new Response(stream).arrayBuffer(), go.importObject)
  go.run(instance).then(failed, failed)
  self.onmessage = ({ data: { op, value } }) => {
    const output = self.orbit(op, value)
    if (!output) return failed()
    self.postMessage(JSON.parse(output))
  }
  self.postMessage('ready')
}

function failed() {
  self.postMessage('failed')
}

boot().catch(failed)
