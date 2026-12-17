kind: perf
module: protoparse
result: pass
commit: 68f3361fc
source: ff8f04ef0fc465fdf6f85750d0065323e5e1c73e7a76ef5bef79a04169aa441a
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" protoparse
measure: 2 cases of 1 twin directories, worst Xo / Go 0.324 over the cases above 5 ms (Proven at or under 1.05), 39s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/protoparse, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/protoparse/none (under 5 ms: startup) | 2.5 | 1.3 | 0.540 |
| bench/perf/protoparse/parse | 780.2 | 251.6 | 0.324 |
