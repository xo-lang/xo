kind: perf
module: sql
result: pass
commit: 31f6ed7cd
source: a70fde24f739c53364534ee60dad0e9c3763abb712dc91fc79bb4f09dd347bbc
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" sql
measure: 2 cases of 1 twin directories, worst Xo / Go 0.738 over the cases above 5 ms (Proven at or under 1.05), 10s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/sqlrow, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/sqlrow/none (under 5 ms: startup) | 1.5 | 2.9 | 1.986 |
| bench/perf/sqlrow/scan | 69.0 | 51.0 | 0.738 |
