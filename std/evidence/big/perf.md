kind: perf
module: big
result: pass
commit: 31f6ed7cd
source: 791550a0978fd7972b3eed1753eca06b625bbb15b5b12b5aa217632dc5956694
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" big
measure: 21 cases of 3 twin directories, worst Xo / Go 0.985 over the cases above 5 ms (Proven at or under 1.05), 1m5s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/big, bench/perf/bigfloat, bench/perf/bigrat, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/big/none (under 5 ms: startup) | 1.5 | 1.2 | 0.800 |
| bench/perf/big/mul | 13.7 | 11.9 | 0.888 |
| bench/perf/big/quorem | 14.9 | 9.0 | 0.601 |
| bench/perf/big/text | 8.6 | 5.4 | 0.625 |
| bench/perf/big/parse | 7.7 | 3.9 | 0.495 |
| bench/perf/big/exp | 61.5 | 58.4 | 0.948 |
| bench/perf/bigfloat/none (under 5 ms: startup) | 1.4 | 1.1 | 0.800 |
| bench/perf/bigfloat/add | 17.1 | 13.5 | 0.777 |
| bench/perf/bigfloat/mul | 22.7 | 11.9 | 0.526 |
| bench/perf/bigfloat/quo | 27.3 | 15.8 | 0.592 |
| bench/perf/bigfloat/sqrt | 14.1 | 10.0 | 0.716 |
| bench/perf/bigfloat/text | 37.2 | 33.8 | 0.913 |
| bench/perf/bigfloat/parse | 23.8 | 13.7 | 0.571 |
| bench/perf/bigrat/none (under 5 ms: startup) | 1.4 | 1.1 | 0.804 |
| bench/perf/bigrat/add | 147.1 | 124.8 | 0.850 |
| bench/perf/bigrat/mul | 241.8 | 237.9 | 0.985 |
| bench/perf/bigrat/quo | 75.1 | 62.6 | 0.834 |
| bench/perf/bigrat/cmp | 25.2 | 2.4 | 0.097 |
| bench/perf/bigrat/tofloat | 42.5 | 23.8 | 0.559 |
| bench/perf/bigrat/text | 24.2 | 20.1 | 0.826 |
| bench/perf/bigrat/parse | 44.7 | 37.8 | 0.852 |
