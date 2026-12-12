kind: perf
module: netip
result: fail
commit: 1c46bf386
source: 479661fd491bd928f6d4bea4ce9b205ddeb4fd15c1fea1801936a003bc76b634
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" netip
measure: 7 cases of 1 twin directories, worst Xo / Go 1.082 over the cases above 5 ms (Proven at or under 1.05), 15s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/netip, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/netip/none (under 5 ms: startup) | 1.4 | 1.1 | 0.800 |
| bench/perf/netip/mixed | 21.1 | 19.8 | 0.954 |
| bench/perf/netip/parse4 | 6.4 | 6.2 | 0.970 |
| bench/perf/netip/parse6 | 9.9 | 9.2 | 0.924 |
| bench/perf/netip/display4 | 9.4 | 6.8 | 0.716 |
| bench/perf/netip/display6 | 20.0 | 11.7 | 0.573 |
| bench/perf/netip/compare | 20.8 | 22.6 | 1.082 |
