# Performance & Benchmarks

The [v0.4.1 audit](../Audit-0.4.1.md) contains the release measurements. In ten interleaved Linux PTY launches per version, median idle RSS for the same file-backed Lua scene was 13,624 KiB on v0.4.0 and 13,522 KiB on the v0.4.1 candidate. The earlier single-sample increase did not reproduce. The cached textarea benchmark returned to zero allocations, and p95 message latency in the matched 60-second Linux PTY/Unix IPC test was 0.580 ms on v0.4.0 and 0.532 ms on the candidate. These are Linux measurements, not cross-platform latency or FPS guarantees.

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
