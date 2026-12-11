kind: perf
module: testing
result: pass
commit: 576da87ed
source: 76732ec96f79359f6c4d086cc66c32c7a1064deca595046a7d0f00362ec627c5
date: 2026-12-11
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" testing
measure: 1 cases of 1 twin directories, worst Xo / Go 0.242 over the cases above 5 ms (Proven at or under 1.05), 11s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/testing, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/testing | 177.8 | 43.1 | 0.242 |
