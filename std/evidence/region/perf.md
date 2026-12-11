kind: perf
module: region
result: fail
commit: 41220e53c
source: a5c91a3f34b57a63a08dcee37df8c5f36d7a83ade8c1ea1270d717cf2bc89bfc
date: 2026-12-11
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" region
measure: 4 cases of 1 twin directories, worst Xo / Go 1.053 over the cases above 5 ms (Proven at or under 1.05), 28s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/region, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/region/none | 90.9 | 94.1 | 1.028 |
| bench/perf/region/map | 92.4 | 95.3 | 1.035 |
| bench/perf/region/scalar | 116.2 | 121.9 | 1.053 |
| bench/perf/region/view | 100.2 | 103.8 | 1.032 |
