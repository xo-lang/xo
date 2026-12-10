kind: perf
module: websocket
result: pass
commit: 31f6ed7cd
source: 827183a7db3aeef4be9fb9d00591dd85cb84a491018c9268107f53408d357ab4
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" websocket
measure: 4 cases of 1 twin directories, worst Xo / Go 0.941 over the cases above 5 ms (Proven at or under 1.05), 50s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/websocket, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/websocket/none (under 5 ms: startup) | 2.9 | 2.2 | 0.744 |
| bench/perf/websocket/small | 278.0 | 256.2 | 0.913 |
| bench/perf/websocket/big | 343.2 | 131.5 | 0.377 |
| bench/perf/websocket/dial | 181.8 | 171.0 | 0.941 |
