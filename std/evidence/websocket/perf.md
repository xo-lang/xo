kind: perf
module: websocket
result: pass
commit: 576da87ed
source: 84c8b4341f2ee24ef0803c88e192233d7f3c6dbbb7936049c4cc054d87570267
date: 2026-12-11
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" websocket
measure: 4 cases of 1 twin directories, worst Xo / Go 0.945 over the cases above 5 ms (Proven at or under 1.05), 48s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/websocket, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/websocket/none (under 5 ms: startup) | 2.8 | 2.1 | 0.751 |
| bench/perf/websocket/small | 282.2 | 255.2 | 0.909 |
| bench/perf/websocket/big | 324.1 | 125.4 | 0.390 |
| bench/perf/websocket/dial | 166.3 | 156.8 | 0.945 |
