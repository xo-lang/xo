kind: perf
module: sql
result: pass
commit: 08df96229
source: 6fcbe55256cceb6e6c83a8bc1884915f1354af139f30499b0968c2f4b16e7d36
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" sql
measure: 2 cases of 1 twin directories, worst Xo / Go 0.730 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/sqlrow, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/sqlrow/none (under 5 ms: startup) | 1.5 | 2.9 | 1.971 |
| bench/perf/sqlrow/scan | 69.5 | 50.5 | 0.730 |
