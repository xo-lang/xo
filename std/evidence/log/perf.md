kind: perf
module: log
result: pass
commit: 7774a9452
source: 18bc980a9e6cae2ddc9039ab3529ec6902c5e9f826d316c1ef8b6d978ae6b372
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" log
measure: 4 cases of 1 twin directories, worst Xo / Go 0.970 over the cases above 5 ms (Proven at or under 1.05), 27s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/log, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/log/none (under 5 ms: startup) | 1.5 | 1.4 | 0.959 |
| bench/perf/log/filtered | 8.6 | 1.2 | 0.145 |
| bench/perf/log/text | 130.4 | 122.1 | 0.933 |
| bench/perf/log/json | 122.4 | 118.8 | 0.970 |
