kind: perf
module: region
result: fail
commit: 31f6ed7cd
source: a5c91a3f34b57a63a08dcee37df8c5f36d7a83ade8c1ea1270d717cf2bc89bfc
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" region
measure: 4 cases of 1 twin directories, worst Xo / Go 1.176 over the cases above 5 ms (Proven at or under 1.05), 30s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/region, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/region/none | 92.5 | 104.8 | 1.130 |
| bench/perf/region/map | 92.7 | 104.8 | 1.130 |
| bench/perf/region/scalar | 116.7 | 130.7 | 1.117 |
| bench/perf/region/view | 100.6 | 118.5 | 1.176 |
