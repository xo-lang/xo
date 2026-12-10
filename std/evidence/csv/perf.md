kind: perf
module: csv
result: pass
commit: 31f6ed7cd
source: a310800b0a103f3af3b3eb16dd9402bc54a9e6c6afd7a6e2e6c059f7345db379
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" csv
measure: 4 cases of 1 twin directories, worst Xo / Go 0.842 over the cases above 5 ms (Proven at or under 1.05), 11s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/csv, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/csv/none (under 5 ms: startup) | 4.7 | 2.3 | 0.496 |
| bench/perf/csv/parse | 39.2 | 24.6 | 0.627 |
| bench/perf/csv/format | 41.3 | 28.6 | 0.694 |
| bench/perf/csv/reader | 34.9 | 29.3 | 0.842 |
