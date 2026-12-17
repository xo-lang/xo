kind: perf
module: region
result: pass
commit: c76751bb9
source: 996b3073caa15476768239b7e94ea6ed249355fa69fb07a1251748574a37d9e1
date: 2026-12-11
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" region
measure: 4 cases of 1 twin directories, worst Xo / Go 0.977 over the cases above 5 ms (Proven at or under 1.05), 27s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/region, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/region/none | 91.5 | 88.7 | 0.977 |
| bench/perf/region/map | 91.6 | 89.7 | 0.974 |
| bench/perf/region/scalar | 115.3 | 106.0 | 0.918 |
| bench/perf/region/view | 100.6 | 96.2 | 0.961 |
