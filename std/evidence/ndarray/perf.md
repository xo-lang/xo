kind: perf
module: ndarray
result: fail
commit: fce4befd6
source: 860d846d0efe49897fe9bdcb9641043dc27d552a357ccb32586a1d7294fe5fe2
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" ndarray
measure: 4 cases of 1 twin directories, worst Xo / Go 1.718 over the cases above 5 ms (Proven at or under 1.05), 12s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/ndarray, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/ndarray/none | 6.1 | 8.6 | 1.384 |
| bench/perf/ndarray/add | 6.8 | 11.0 | 1.621 |
| bench/perf/ndarray/mul | 6.8 | 11.0 | 1.626 |
| bench/perf/ndarray/sum | 6.9 | 11.9 | 1.718 |
