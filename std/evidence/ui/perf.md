kind: perf
module: ui
result: pass
commit: 31f6ed7cd
source: fbc813e2c15446985fcb274a8709114a6a49f84d8b348cd1604e0ca58edd0352
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" ui
measure: 3 cases of 1 twin directories, worst Xo / Go 0.603 over the cases above 5 ms (Proven at or under 1.05), 31s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/ui, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/ui/none (under 5 ms: startup) | 1.7 | 1.4 | 0.819 |
| bench/perf/ui/render | 442.0 | 265.6 | 0.603 |
| bench/perf/ui/build | 114.1 | 30.5 | 0.267 |
