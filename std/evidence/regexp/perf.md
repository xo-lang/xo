kind: perf
module: regexp
result: fail
commit: 31f6ed7cd
source: 745fbd2243ad8133cdf2492e91e9a5bd72c0597031980bf4117b135fa7ff5a0d
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" regexp
measure: 6 cases of 1 twin directories, worst Xo / Go 1.062 over the cases above 5 ms (Proven at or under 1.05), 25s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/regexp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/regexp/none (under 5 ms: startup) | 2.1 | 1.5 | 0.732 |
| bench/perf/regexp/compile | 113.7 | 67.2 | 0.592 |
| bench/perf/regexp/match | 53.2 | 48.7 | 0.910 |
| bench/perf/regexp/find_all | 100.1 | 87.8 | 0.876 |
| bench/perf/regexp/replace_all | 69.8 | 74.3 | 1.062 |
| bench/perf/regexp/captures | 11.2 | 9.1 | 0.808 |
