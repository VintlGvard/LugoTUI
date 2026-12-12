# Performance & Benchmarks

## v0.5.0 independent audit

After commit `202a69c` (focus traversal reuse), `RenderDiffPass` measured 234.75 µs, 544 B and 10 allocations per operation. After commit `c01aa56` (direct ASCII print path), all three `CanvasPrintASCII` fixtures (`direct`, `direct-buffer`, `draw`) measured 0 B and 0 allocations per operation.

Linux PTY idle RSS (`80×24`, `TERM=xterm-256color`, `GOMAXPROCS=2`, `THP=[always] madvise never`, 3 alternating runs, 5 s idle window with 0 PTY bytes and 0 voluntary ctxt switches on the measured thread) in the subsequent independent audit series on `c01aa56`:

| Mode | Three runs (KiB) | Median / Max (KiB) |
| --- | --- | ---: |
| Pure Go | 13,080 / 16,292 / 15,832 | 15,832 / 16,292 (15.91 MiB) |
| Lua retained | 15,948 / 14,200 / 15,940 | 15,940 / 15,948 (15.57 MiB) |
| Lua reactive | 15,968 / 14,244 / 16,272 | 15,968 / 16,272 (15.89 MiB) |
| Hybrid | 16,256 / 13,848 / 16,252 | 16,252 / 16,256 (15.88 MiB) |

## v0.5.0 pre-release comparison

Measured on Linux amd64, Core i5-12450H, Go `1.27.4-X:nodwarf5`, `-cpu=1 -benchmem -benchtime=250ms -count=5` (medians across 5 runs). Baseline is `v0.4.1` (`8b906d9`), `DevTools checkpoint` is `c9c1552`, and `v0.5.0 pre-audit` is after CoW overlay/binding indexing (`03a9663`) and model snapshot cloning optimization (`33df465`), with DevTools off.

| Fixture | v0.4.1 baseline | DevTools checkpoint | v0.5.0 pre-audit |
| --- | ---: | ---: | ---: |
| InitLoad | 5.336 ms / 2,596,159 / 35,556 | 5.285 ms / 2,662,300 / 35,956 | 5.210 ms / 2,662,284 / 35,956 |
| RenderDiffPass | 195.63 µs / 160 / 7 | 248.23 µs / 1,040 / 20 | 242.88 µs / 1,040 / 20 |
| Viewport, 5,000 lines | 66.621 ms / 27,480,832 / 5,005 | 124.83 µs / 368 / 4 | 124.38 µs / 368 / 4 |
| VirtualList, 50,000 fixed warm | — | 156.60 µs / 368 / 4 | 149.66 µs / 368 / 4 |
| VirtualList, 50,000 variable warm | — | 144.73 µs / 368 / 4 | 137.93 µs / 368 / 4 |
| Sparse patch, 4,000 leaves (median / p95) | 12.479 ms / p95 16.471 ms / 5,395,600 / 24,159 | 1.188 ms / p95 1.861 ms / 482,057 / 64 | 0.611 ms / p95 1.095 ms / 480,906 / 64 |
| Memo, 1,000 leaves (full → memo) | — | — | 4.257 ms / 2,819,056 → 0.786 ms / 482,184 (−81.5% / −82.9%) |
| LuaRender, 200-node memo (full → memo) | — | — | 1.017 ms / 597,940 → 0.111 ms / 63,177 (−89.1% / −89.4%) |
| CanvasPrintASCII & MatchKeymap/* | direct: 2.70 µs / 784 / 37; keymap: 2.51 µs / 768 / 49 | draw & keymap: 0 B/op, 0 allocs/op | draw & keymap: 0 B/op, 0 allocs/op |

Stripped static Linux/amd64 CLI (`CGO_ENABLED=0 -buildvcs=false -trimpath -ldflags='-s -w'`): **8,425,632 B (8.04 MiB)** vs 10 MiB budget (updated after final audit edits to **8,433,824 B / 8.04 MiB**).
Linux PTY idle RSS (`GOMAXPROCS=2`, watcher off, THP `[always] madvise never`, 3 alternating runs, 5 s idle window with 0 PTY bytes and (0, 0) ctxt switches): Pure Go **15,900 KiB median / 16,324 KiB (15.94 MiB) max**, Lua retained **16,224 / 16,268 KiB (15.89 MiB)**, Lua reactive **16,268 / 16,308 KiB (15.93 MiB)**, Hybrid **16,408 / 16,416 KiB (16.03 MiB)**. Hybrid exceeded 16 MiB by 24–32 KiB with `8,192 KiB` of `AnonHugePages`, versus 14.03 MiB RSS with `6,144 KiB` of `AnonHugePages`. The 2 MiB step explains much of the variation, but RSS also varies at the same huge-page count. Live Go `HeapAlloc` for a static scene was ~1.2–1.3 MiB. In the subsequent independent audit series, all modes stayed within 16 MiB (max 16,292 KiB / **15.91 MiB** overall, Hybrid max 16,256 KiB / **15.88 MiB**). The 16 MiB budget remains unchanged; the historical +32 KiB overshoot under `THP=always` is an owner-approved documented exception.

## v0.5.0 development checkpoint

These are earlier checkpoint measurements, not the final v0.5.0 gate. Baseline is the `v0.4.1` fixture commit, `Lua/Hybrid checkpoint` is the post-Lua integration snapshot, and `DevTools checkpoint` is with DevTools off. Linux amd64, Core i5-12450H, Go `1.27.4-X:nodwarf5`, pinned to CPU 4, five alternating runs with `-benchtime=250ms` per fixture. Values are median time/op, bytes/op and allocations/op. The simulation screen does not measure terminal throughput.

| Fixture | v0.4.1 baseline | Lua/Hybrid checkpoint | DevTools checkpoint |
| --- | ---: | ---: | ---: |
| Unchanged render diff | 195.63 µs / 160 / 7 | 251.94 µs / 1,040 / 20 | 248.23 µs / 1,040 / 20 |
| Viewport, 5,000 lines | 66.621 ms / 27,480,832 / 5,005 | 125.88 µs / 368 / 4 | 124.83 µs / 368 / 4 |
| VirtualList, 50,000 variable-height rows, warm | — | 146.82 µs / 368 / 4 | 144.73 µs / 368 / 4 |
| Sparse patch, 4,000 leaves (no draw) | 12.479 ms / 5,395,600 / 24,159 | 1.180 ms / 482,061 / 64 | 1.188 ms / 482,057 / 64 |

In the separate 80×24, 97-node DevTools fixture, default mode and an enabled but closed inspector both measured 352 B/op and 2 allocs/op (68.10 and 68.06 µs/op). Debug IPC alone measured 416 B/op and 3 allocs/op (87.99 µs/op). Do not compare the default render fixture against a measured overlay as if both did the same work.

```sh
go test ./tui -run '^$' -bench '^Benchmark(InitLoad|RenderDiffPass|Viewport5000|VirtualList50000)$' -cpu 1 -benchmem -benchtime=250ms
go test ./tui -run '^$' -bench '^BenchmarkFoundation$/^4000$/^sparse-patch$' -cpu 1 -benchmem -benchtime=250ms
go test ./internal/runtime -run '^$' -bench '^BenchmarkDevToolsFrame$' -cpu 1 -benchmem -benchtime=250ms
```

For a comparison, use the same scene, toolchain, affinity and flags on each revision; alternate the revisions across trials. Report p95 separately from `ns/op`. The DevTools checkpoint's maximum sparse-patch p95 in this series was 1.968 ms, while the earlier Lua/Hybrid checkpoint reached 3.534 ms against a 3 ms target (subsequently reduced to 1.000–1.095 ms p95 after indexing). The checkpoint's maximum Linux PTY idle RSS was 16,364 KiB with THP `always`, just 20 KiB below the 16 MiB budget; earlier series exceeded it. Reactive Lua still retains model and VM rollback snapshots. The full comparison, soak and native platform runs remain separate gates.

## v0.4.1 comparison

In ten interleaved Linux PTY launches per version, median idle RSS for the same file-backed Lua scene was 13,624 KiB on v0.4.0 and 13,522 KiB on the v0.4.1 candidate. The earlier single-sample increase did not reproduce. The cached textarea benchmark returned to zero allocations, and p95 message latency in the matched 60-second Linux PTY/Unix IPC test was 0.580 ms on v0.4.0 and 0.532 ms on the candidate. These are Linux measurements, not cross-platform latency or FPS guarantees.

The historical measurements below compared `v0.3.3`, `v0.4.0`, and the former hardening tree before restoration of the published `Node.Cache`. They were taken on Linux amd64 (Intel Core i5-12450H, Go `1.27.4-X:nodwarf5`).

## Go tree mutation and Linux idle audit supplement

`GOMAXPROCS=2 go test ./tui -run '^$' -bench '^BenchmarkFoundation$' -benchmem -cpu 2 -count 5 -benchtime=100x` uses the same [public-API fixture](../tui/foundation_benchmark_test.go) on all three revisions. Each cell below is the median of five per-run p95 values, in ms. Sizes count leaf nodes plus one root. Sparse changes one explicit ID; dense replaces the root. Neither mutation includes drawing. Runs were sequential by revision, not interleaved.

| Leaves | Scenario | v0.3.3 | v0.4.0 tag | Audited |
| ---: | --- | ---: | ---: | ---: |
| 8 | LoadView + Close | 0.036 | 0.025 | 0.025 |
| 8 | Sparse patch | 0.029 | 0.029 | 0.022 |
| 8 | Dense replace | 0.025 | 0.025 | 0.026 |
| 100 | LoadView + Close | 0.253 | 0.237 | 0.284 |
| 100 | Sparse patch | 0.302 | 0.353 | 0.288 |
| 100 | Dense replace | 0.453 | 0.421 | 0.431 |
| 1,000 | LoadView + Close | 2.758 | 2.838 | 2.620 |
| 1,000 | Sparse patch | 3.000 | 3.054 | 2.831 |
| 1,000 | Dense replace | 3.682 | 3.611 | 3.564 |
| 4,000 | LoadView + Close | 10.405 | 10.459 | 10.508 |
| 4,000 | Sparse patch | 12.105 | 12.301 | 11.794 |
| 4,000 | Dense replace | 13.789 | 13.541 | 13.779 |

At 4,000 leaves, sparse patch returned from 6,424,944 B/op and 24,308 allocs/op on the tag to the v0.3.3 cost of 5,395,600 B/op and 24,159 allocs/op. Dense replace still clones and validates the whole tree. The 100-leaf startup p95 was 12.3% above baseline in the block sample. With nine interleaved runs per revision at 500 operations per run, the p95 medians were 0.335 → 0.333 → 0.342 ms (+2.3% versus baseline); ranges overlapped. The original magnitude did not reproduce.

Linux amd64, `GOMAXPROCS=2`, 80×24 controlling PTY, a single static Text widget with no IPC or animation. One 5-second window started during the first frame; the sampled PTY bytes include its remaining bytes. All six process samples showed 0 additional CPU ticks (`CLK_TCK=100`) and exited with Ctrl+Q.

| Fixture | Sample | v0.3.3 | v0.4.0 tag | Audited |
| --- | --- | ---: | ---: | ---: |
| Go static | RSS (KiB) | 9,628 | 13,500 | 13,644 |
| Go static | Voluntary context switches across threads | 1 | 2 | 2 |
| Lua file | RSS (KiB) | 11,824 | 11,604 | 13,792 |
| Lua file | Voluntary context switches across threads | 320 | 352 | 235 |

Context switches are not a direct wakeup count. These single-window RSS values are not a heap-retention or equivalence claim. The Lua run includes the file watcher; the two modes are not directly comparable.

Each cell is the median `ns/op / B/op / allocs/op`, rounded to whole units except sub-100 ns timings. Ten samples per version, `GOMAXPROCS=2`, `-cpu 2`, `-benchtime=100ms`; runs were grouped by version, not interleaved or CPU-pinned. The hardened sample predates the final reentrant IPC guard (A13); the measured workloads do not call the guarded APIs.

| Workload | v0.3.3 | v0.4.0 tag | Hardened tree |
|---|---:|---:|---:|
| Lua demo load + close | 3,857,332 / 2,594,171 / 35,540 | 3,837,403 / 2,596,338 / 35,557 | 3,987,080 / 2,596,338 / 35,557 |
| Layout of demo, 120×40 | 135,897 / 3,152 / 56 | 134,754 / 3,152 / 56 | 136,064 / 3,152 / 56 |
| Warm unchanged demo frame | 188,808 / 176 / 14 | 189,644 / 1,120 / 33 | 188,204 / 176 / 14 |
| Warm textarea frame | 61,599 / 0 / 0 | 131,078 / 944 / 19 | 59,487 / 0 / 0 |
| Layout of 1,000 text children, 120×40 | 1,237,561 / 74,816 / 12 | 1,254,866 / 74,816 / 12 | 1,273,446 / 74,816 / 12 |
| Lua `notes_changed` action | 272,965 / 150,368 / 1,230 | 319,368 / 202,488 / 1,391 | 280,388 / 156,039 / 658 |
| Same action followed by draw | 649,292 / 158,403 / 1,336 | 695,996 / 211,704 / 1,546 | 683,702 / 163,773 / 764 |
| Collection cache hit | 16.37 / 0 / 0 | 152.70 / 440 / 9 | 21.75 / 0 / 0 |

The collection test includes context construction in each measured hit after the decomposition; a normal frame creates one context for the scene, not one per item. The hardened test still measures context construction, but without action callbacks. The remaining ~5 ns cost is visible in the microbenchmark. The action-plus-draw median is 5.3% above baseline, but the timing ranges overlap; it is not cleared as a performance gate.

`--check` process startup, 10 launches, median wall time / peak RSS (Linux `wait4`): **8.89 ms / 18,682 KiB**, **9.29 ms / 18,698 KiB**, **8.16 ms / 18,728 KiB** respectively. Ranges overlap. Stripped static CLI binaries were **6,062,240 / 6,135,968 / 6,140,064 bytes**. An automated Linux PTY saw the same 22,249 bytes and identical restored terminal attributes on one normal Ctrl+Q run per version. This is not a throughput or idle measurement.

Reproduce suite measurements from each source tree:

```sh
GOMAXPROCS=2 go test -run '^$' -bench . -benchmem -cpu 2 -count 10 -benchtime=100ms ./...
CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /tmp/lugotui-bench ./cmd/lugotui
```

An idle runner stops its animation ticker when no visible component needs it. File-backed apps also poll file metadata every 150 ms. Idle CPU, wakeups, sustained stream latency and native macOS/Windows terminal performance were not measured in this comparison.
