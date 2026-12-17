kind: perf
module: sql
result: pass
commit: 68f3361fc
source: 3d85532025d72b6c06a02f3bee9723dff5b1c6c7d66f235ef969c5d9d2a88bbc
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" sql
measure: 2 cases of 1 twin directories, worst Xo / Go 0.886 over the cases above 5 ms (Proven at or under 1.05), 10s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/sqlrow, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/sqlrow/none (under 5 ms: startup) | 1.6 | 2.9 | 1.829 |
| bench/perf/sqlrow/scan | 71.4 | 63.0 | 0.886 |
