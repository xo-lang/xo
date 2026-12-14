kind: perf
module: heap
result: pass
commit: 28cc37dd4
source: e168e8eed85b199d9a02ee6d0c6f1982fb69cc99d3569c5740a630a5882a0cf0
date: 2026-12-14
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" heap
measure: 4 cases of 1 twin directories, worst Xo / Go 1.014 over the cases above 5 ms (Proven at or under 1.05), 23s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/heap, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/heap/none (under 5 ms: startup) | 1.6 | 1.1 | 0.672 |
| bench/perf/heap/sort | 102.3 | 98.8 | 0.970 |
| bench/perf/heap/steady | 158.8 | 152.7 | 0.961 |
| bench/perf/heap/fix | 32.3 | 32.8 | 1.014 |
