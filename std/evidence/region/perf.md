kind: perf
module: region
result: pass
commit: b0693acd9
source: 996b3073caa15476768239b7e94ea6ed249355fa69fb07a1251748574a37d9e1
date: 2026-12-11
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" region
measure: 4 cases of 1 twin directories, worst Xo / Go 1.028 over the cases above 5 ms (Proven at or under 1.05), 28s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/region, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/region/none | 92.8 | 95.4 | 1.028 |
| bench/perf/region/map | 92.7 | 95.4 | 1.025 |
| bench/perf/region/scalar | 116.8 | 110.6 | 0.945 |
| bench/perf/region/view | 102.4 | 103.3 | 1.005 |
