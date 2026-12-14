kind: perf
module: brotli
result: fail
commit: e70a24785
source: a1bd87b4be9f86af8a08479ca393ee66516dbb66493eb3a7328e4e61a4569e71
date: 2026-12-14
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" brotli
measure: 10 cases of 1 twin directories, worst Xo / Go 1.062 over the cases above 5 ms (Proven at or under 1.05), 44s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/brotli, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/brotli/none (under 5 ms: startup) | 2.1 | 1.0 | 0.493 |
| bench/perf/brotli/text | 67.4 | 70.4 | 1.052 |
| bench/perf/brotli/html | 38.1 | 30.5 | 0.809 |
| bench/perf/brotli/mixed | 32.0 | 31.3 | 0.982 |
| bench/perf/brotli/chunk1 | 8.5 | 4.2 | 0.489 |
| bench/perf/brotli/chunk4k | 20.5 | 19.3 | 0.942 |
| bench/perf/brotli/chunkall | 67.9 | 72.0 | 1.062 |
| bench/perf/brotli/enc1 | 73.1 | 23.7 | 0.328 |
| bench/perf/brotli/enc6 | 48.9 | 35.1 | 0.717 |
| bench/perf/brotli/enc11 | 249.6 | 236.8 | 0.951 |
