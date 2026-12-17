kind: perf
module: sqlite
result: pass
commit: 31f6ed7cd
source: d90de078621cc593818597030647ea174d1d1145e29de18440b0d4e16de8616f
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" sqlite
measure: 4 cases of 1 twin directories, worst Xo / Go 0.773 over the cases above 5 ms (Proven at or under 1.05), 58s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/sqlite, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/sqlite/none (under 5 ms: startup) | 2.2 | 1.8 | 0.830 |
| bench/perf/sqlite/insert | 42.9 | 33.1 | 0.773 |
| bench/perf/sqlite/point | 102.6 | 78.7 | 0.771 |
| bench/perf/sqlite/scan | 55.1 | 32.2 | 0.583 |
