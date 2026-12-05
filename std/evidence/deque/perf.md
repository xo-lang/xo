kind: perf
module: deque
result: pass
commit: f023c39d3
source: f17015181d59f9bb234d9c0e9dbd788aaa75883cc549df60d555ea829cb6c49a
date: 2026-12-05
host: darwin/arm64 (macOS 27.2)
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64 (macOS 27.2)" deque
measure: 3 cases of 1 twin directories, worst Xo / Go 0.171 over the cases above 5 ms (Proven at or under 1.05), 28s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/deque, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/deque/queue | 415.7 | 71.2 | 0.171 |
| bench/perf/deque/both | 270.3 | 45.3 | 0.168 |
| bench/perf/deque/none (under 5 ms: startup) | 2.8 | 2.5 | 0.903 |
