kind: perf
module: netip
result: fail
commit: 40d83212f
source: 479661fd491bd928f6d4bea4ce9b205ddeb4fd15c1fea1801936a003bc76b634
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" netip
measure: 7 cases of 1 twin directories, worst Xo / Go 1.129 over the cases above 5 ms (Proven at or under 1.05), 14s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/netip, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/netip/none (under 5 ms: startup) | 2.1 | 1.7 | 0.793 |
| bench/perf/netip/mixed | 28.0 | 26.4 | 0.867 |
| bench/perf/netip/parse4 | 8.2 | 12.2 | 1.079 |
| bench/perf/netip/parse6 | 13.6 | 16.3 | 0.943 |
| bench/perf/netip/display4 | 12.3 | 9.0 | 0.729 |
| bench/perf/netip/display6 | 22.6 | 13.6 | 0.606 |
| bench/perf/netip/compare | 24.0 | 27.2 | 1.129 |
