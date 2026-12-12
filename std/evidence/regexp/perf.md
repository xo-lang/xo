kind: perf
module: regexp
result: fail
commit: 1c46bf386
source: 745fbd2243ad8133cdf2492e91e9a5bd72c0597031980bf4117b135fa7ff5a0d
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" regexp
measure: 6 cases of 1 twin directories, worst Xo / Go 1.067 over the cases above 5 ms (Proven at or under 1.05), 24s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/regexp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/regexp/none (under 5 ms: startup) | 2.0 | 1.4 | 0.730 |
| bench/perf/regexp/compile | 114.3 | 67.3 | 0.590 |
| bench/perf/regexp/match | 52.4 | 47.6 | 0.910 |
| bench/perf/regexp/find_all | 98.0 | 86.1 | 0.879 |
| bench/perf/regexp/replace_all | 69.7 | 74.4 | 1.067 |
| bench/perf/regexp/captures | 11.3 | 9.1 | 0.800 |
