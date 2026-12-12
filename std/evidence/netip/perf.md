kind: perf
module: netip
result: pass
commit: ea994eb2c
source: 479661fd491bd928f6d4bea4ce9b205ddeb4fd15c1fea1801936a003bc76b634
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" netip
measure: 7 cases of 1 twin directories, worst Xo / Go 0.996 over the cases above 5 ms (Proven at or under 1.05), 13s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/netip, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/netip/none (under 5 ms: startup) | 1.4 | 1.1 | 0.803 |
| bench/perf/netip/mixed | 20.8 | 17.3 | 0.822 |
| bench/perf/netip/parse4 | 6.2 | 6.2 | 0.992 |
| bench/perf/netip/parse6 | 10.0 | 9.4 | 0.918 |
| bench/perf/netip/display4 | 9.5 | 7.1 | 0.738 |
| bench/perf/netip/display6 | 20.0 | 10.9 | 0.539 |
| bench/perf/netip/compare | 20.6 | 20.5 | 0.996 |
