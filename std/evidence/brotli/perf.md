kind: perf
module: brotli
result: pass
commit: f3cbc8212
source: c50f980488d104ce52f3449ce2c9821c46bb3c62d22f733eb60b8c661b6d1d17
date: 2026-12-10
host: darwin/arm64
arch: darwin/arm64
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" brotli
measure: 7 cases of 1 twin directories, worst Xo / Go 0.983 over the cases above 5 ms (Proven at or under 1.05), 29s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/brotli, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/brotli/none | 5.6 | 3.5 | 0.639 |
| bench/perf/brotli/text | 66.5 | 60.0 | 0.904 |
| bench/perf/brotli/html | 37.0 | 29.8 | 0.789 |
| bench/perf/brotli/mixed | 32.8 | 27.5 | 0.851 |
| bench/perf/brotli/enc1 | 44.8 | 24.6 | 0.567 |
| bench/perf/brotli/enc6 | 32.5 | 28.8 | 0.900 |
| bench/perf/brotli/enc11 | 207.9 | 204.3 | 0.983 |
