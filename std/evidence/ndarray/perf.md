kind: perf
module: ndarray
result: pass
commit: 72dfc8ba2
source: 319759ff8a3b08977e2268b12a16a080f6d899ada55dee60f1a8919cadd1aacf
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" ndarray
measure: 4 cases of 1 twin directories, worst Xo / Go 1.000 over the cases above 5 ms (Proven at or under 1.05), 10s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/ndarray, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/ndarray/none | 5.9 | 5.9 | 0.997 |
| bench/perf/ndarray/add | 8.8 | 8.8 | 0.989 |
| bench/perf/ndarray/mul | 8.8 | 8.8 | 1.000 |
| bench/perf/ndarray/sum | 6.5 | 6.4 | 0.989 |
