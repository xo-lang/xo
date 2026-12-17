kind: perf
module: brotli
result: pass
commit: 28cc37dd4
source: 47e34dee79b64c5f63d5b69be179137d0de936fc36e60a4536130a02864ca3fd
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" brotli
measure: 10 cases of 1 twin directories, worst Xo / Go 0.948 over the cases above 5 ms (Proven at or under 1.05), 42s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/brotli, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/brotli/none (under 5 ms: startup) | 2.4 | 1.1 | 0.471 |
| bench/perf/brotli/text | 73.0 | 66.7 | 0.917 |
| bench/perf/brotli/html | 42.5 | 30.1 | 0.708 |
| bench/perf/brotli/mixed | 32.5 | 29.4 | 0.902 |
| bench/perf/brotli/chunk1 | 8.2 | 4.0 | 0.487 |
| bench/perf/brotli/chunk4k | 21.9 | 18.4 | 0.833 |
| bench/perf/brotli/chunkall | 73.4 | 67.6 | 0.924 |
| bench/perf/brotli/enc1 | 57.2 | 22.7 | 0.395 |
| bench/perf/brotli/enc6 | 50.6 | 33.1 | 0.662 |
| bench/perf/brotli/enc11 | 239.2 | 226.8 | 0.948 |
