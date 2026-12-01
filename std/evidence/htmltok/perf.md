kind: perf
module: htmltok
result: pass
commit: 429b479da
source: 77e6acbc9c11dd1b8587d9c9156b904db0539a8bc4c73ed4848124c86f6f9754
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" htmltok
measure: 3 cases of 1 twin directories, worst Xo / Go 0.593 over the cases above 5 ms (Proven at or under 1.05), 20s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/htmltok, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/htmltok/none (under 5 ms: startup) | 1.6 | 1.2 | 0.749 |
| bench/perf/htmltok/next | 97.6 | 57.7 | 0.593 |
| bench/perf/htmltok/token | 235.8 | 111.8 | 0.476 |
