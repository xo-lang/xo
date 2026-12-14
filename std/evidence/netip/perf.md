kind: perf
module: netip
result: pass
commit: 9dbe79144
source: 479661fd491bd928f6d4bea4ce9b205ddeb4fd15c1fea1801936a003bc76b634
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" netip
measure: 7 cases of 1 twin directories, worst Xo / Go 0.992 over the cases above 5 ms (Proven at or under 1.05), 15s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/netip, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/netip/none (under 5 ms: startup) | 1.5 | 1.1 | 0.715 |
| bench/perf/netip/mixed | 20.9 | 17.1 | 0.809 |
| bench/perf/netip/parse4 | 6.2 | 5.9 | 0.944 |
| bench/perf/netip/parse6 | 9.9 | 9.0 | 0.897 |
| bench/perf/netip/display4 | 9.4 | 6.8 | 0.720 |
| bench/perf/netip/display6 | 19.8 | 9.5 | 0.473 |
| bench/perf/netip/compare | 20.4 | 20.5 | 0.992 |
