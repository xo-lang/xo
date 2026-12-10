kind: perf
module: brotli
result: pass
commit: a85319d0c
source: 90a1da79c8e35566a7d3a27d4f5655c6a59fa41daacd3706b99b238876b65ba9
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" brotli
measure: 10 cases of 1 twin directories, worst Xo / Go 1.019 over the cases above 5 ms (Proven at or under 1.05), 42s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/brotli, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/brotli/none (under 5 ms: startup) | 2.2 | 1.2 | 0.558 |
| bench/perf/brotli/text | 66.6 | 67.3 | 1.007 |
| bench/perf/brotli/html | 37.4 | 30.4 | 0.811 |
| bench/perf/brotli/mixed | 29.8 | 30.0 | 1.013 |
| bench/perf/brotli/chunk1 | 8.0 | 4.1 | 0.510 |
| bench/perf/brotli/chunk4k | 20.3 | 18.3 | 0.905 |
| bench/perf/brotli/chunkall | 66.5 | 67.9 | 1.019 |
| bench/perf/brotli/enc1 | 71.2 | 22.7 | 0.319 |
| bench/perf/brotli/enc6 | 42.6 | 33.0 | 0.773 |
| bench/perf/brotli/enc11 | 237.7 | 224.4 | 0.944 |
