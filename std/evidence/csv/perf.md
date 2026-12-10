kind: perf
module: csv
result: pass
commit: c8d39f952
source: a310800b0a103f3af3b3eb16dd9402bc54a9e6c6afd7a6e2e6c059f7345db379
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" csv
measure: 4 cases of 1 twin directories, worst Xo / Go 0.889 over the cases above 5 ms (Proven at or under 1.05), 11s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/csv, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/csv/none (under 5 ms: startup) | 4.7 | 2.3 | 0.498 |
| bench/perf/csv/parse | 39.4 | 25.1 | 0.637 |
| bench/perf/csv/format | 41.3 | 29.1 | 0.705 |
| bench/perf/csv/reader | 34.0 | 30.7 | 0.889 |
