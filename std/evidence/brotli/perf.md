kind: perf
module: brotli
result: pass
commit: 578964898
source: 1e843c39a1905bacd9ece040bc1a36d48b7ef482f346a1a2920b99c98ae3db28
date: 2026-12-11
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" brotli
measure: 10 cases of 1 twin directories, worst Xo / Go 1.022 over the cases above 5 ms (Proven at or under 1.05), 43s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/brotli, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/brotli/none (under 5 ms: startup) | 2.0 | 1.2 | 0.567 |
| bench/perf/brotli/text | 66.8 | 66.4 | 0.997 |
| bench/perf/brotli/html | 37.3 | 29.5 | 0.791 |
| bench/perf/brotli/mixed | 30.2 | 29.5 | 0.976 |
| bench/perf/brotli/chunk1 | 8.0 | 4.1 | 0.505 |
| bench/perf/brotli/chunk4k | 20.3 | 18.6 | 0.917 |
| bench/perf/brotli/chunkall | 66.8 | 68.3 | 1.022 |
| bench/perf/brotli/enc1 | 73.2 | 22.9 | 0.315 |
| bench/perf/brotli/enc6 | 43.8 | 32.8 | 0.752 |
| bench/perf/brotli/enc11 | 237.7 | 223.7 | 0.940 |
