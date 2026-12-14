kind: perf
module: mmap
result: pass
commit: e70a24785
source: 9c49bd214781a2f7b12165b56a6e0a998abd5f1564b73c90e04579f725047ac2
date: 2026-12-14
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" mmap
measure: 4 cases of 1 twin directories, worst Xo / Go 1.040 over the cases above 5 ms (Proven at or under 1.05), 7s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/mmap, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/mmap/none | 19.7 | 20.4 | 1.040 |
| bench/perf/mmap/pages | 20.1 | 20.7 | 1.023 |
| bench/perf/mmap/views | 20.3 | 20.8 | 1.029 |
| bench/perf/mmap/churn | 21.2 | 21.6 | 1.026 |
