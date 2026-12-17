kind: perf
module: width
result: pass
commit: 0b6c843a5
source: 0b1c1107fc4e722e91e7a8d41f6774988eabbd5345b40a9016f54d7f3f4d4acc
date: 2026-12-11
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" width
measure: 6 cases of 1 twin directories, worst Xo / Go 0.852 over the cases above 5 ms (Proven at or under 1.05), 23s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/width, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/width/none (under 5 ms: startup) | 1.4 | 1.1 | 0.800 |
| bench/perf/width/all | 20.2 | 7.8 | 0.384 |
| bench/perf/width/text | 64.4 | 54.8 | 0.852 |
| bench/perf/width/fold | 81.9 | 48.3 | 0.587 |
| bench/perf/width/widen | 113.7 | 75.0 | 0.661 |
| bench/perf/width/narrow | 81.9 | 60.9 | 0.741 |
