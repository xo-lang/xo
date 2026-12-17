kind: perf
module: websocket
result: pass
commit: bd45cebe9
source: 287ff5aa514c9a7fbfe1f44a5bce6f0288f9d94850c2dfde1ef7b4051f717fbb
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" websocket
measure: 4 cases of 1 twin directories, worst Xo / Go 0.952 over the cases above 5 ms (Proven at or under 1.05), 51s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/websocket, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/websocket/none (under 5 ms: startup) | 3.3 | 2.3 | 0.696 |
| bench/perf/websocket/small | 282.2 | 252.6 | 0.890 |
| bench/perf/websocket/big | 359.7 | 137.9 | 0.386 |
| bench/perf/websocket/dial | 185.3 | 177.2 | 0.952 |
