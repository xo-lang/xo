kind: perf
module: mmap
result: pass
commit: 1c46bf386
source: 9c49bd214781a2f7b12165b56a6e0a998abd5f1564b73c90e04579f725047ac2
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" mmap
measure: 4 cases of 1 twin directories, worst Xo / Go 0.983 over the cases above 5 ms (Proven at or under 1.05), 7s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/mmap, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/mmap/none | 19.5 | 18.9 | 0.976 |
| bench/perf/mmap/pages | 19.6 | 19.1 | 0.977 |
| bench/perf/mmap/views | 19.6 | 19.1 | 0.974 |
| bench/perf/mmap/churn | 20.5 | 20.1 | 0.983 |
