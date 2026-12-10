kind: perf
module: embed
result: pass
commit: 31f6ed7cd
source: 25038632f22a1ce8a5fd97eda6ce0c98e93ac5e75066e9197300ca47eb62b083
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" embed
measure: 4 cases of 1 twin directories, worst Xo / Go 0.477 over the cases above 5 ms (Proven at or under 1.05), 36s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/embed, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/embed/none (under 5 ms: startup) | 1.5 | 1.3 | 0.844 |
| bench/perf/embed/read | 306.9 | 144.1 | 0.469 |
| bench/perf/embed/text | 305.9 | 145.9 | 0.477 |
| bench/perf/embed/sub | 73.2 | 30.9 | 0.423 |
