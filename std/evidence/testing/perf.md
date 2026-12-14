kind: perf
module: testing
result: pass
commit: 7cf1d245d
source: 8d61a8f543b452a845a475faeeffce141a5f775e1ee7b10c70ae766df1314a08
date: 2026-12-14
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" testing
measure: 1 cases of 1 twin directories, worst Xo / Go 0.280 over the cases above 5 ms (Proven at or under 1.05), 11s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/testing, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/testing | 180.8 | 50.0 | 0.280 |
