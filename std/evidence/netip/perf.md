kind: perf
module: netip
result: fail
commit: 31f6ed7cd
source: 479661fd491bd928f6d4bea4ce9b205ddeb4fd15c1fea1801936a003bc76b634
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" netip
measure: 7 cases of 1 twin directories, worst Xo / Go 1.098 over the cases above 5 ms (Proven at or under 1.05), 14s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/netip, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/netip/none (under 5 ms: startup) | 1.5 | 1.2 | 0.797 |
| bench/perf/netip/mixed | 21.7 | 18.9 | 0.856 |
| bench/perf/netip/parse4 | 6.3 | 6.3 | 1.000 |
| bench/perf/netip/parse6 | 10.0 | 9.0 | 0.883 |
| bench/perf/netip/display4 | 9.5 | 6.3 | 0.661 |
| bench/perf/netip/display6 | 19.8 | 13.7 | 0.694 |
| bench/perf/netip/compare | 20.6 | 22.5 | 1.098 |
