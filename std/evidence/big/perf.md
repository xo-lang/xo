kind: perf
module: big
result: pass
commit: a1feed6c1
source: 80e2251d42670a3eeeff43a688fbc05b1284632030376c8990d393ff9530f3ef
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" big
measure: 21 cases of 3 twin directories, worst Xo / Go 0.971 over the cases above 5 ms (Proven at or under 1.05), 1m7s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/big, bench/perf/bigfloat, bench/perf/bigrat, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/big/none (under 5 ms: startup) | 1.6 | 1.1 | 0.697 |
| bench/perf/big/mul | 13.5 | 12.0 | 0.880 |
| bench/perf/big/quorem | 15.1 | 9.1 | 0.596 |
| bench/perf/big/text | 9.1 | 5.4 | 0.598 |
| bench/perf/big/parse | 7.9 | 4.0 | 0.506 |
| bench/perf/big/exp | 66.0 | 61.3 | 0.928 |
| bench/perf/bigfloat/none (under 5 ms: startup) | 1.6 | 1.1 | 0.706 |
| bench/perf/bigfloat/add | 18.3 | 11.7 | 0.636 |
| bench/perf/bigfloat/mul | 24.4 | 13.6 | 0.557 |
| bench/perf/bigfloat/quo | 28.0 | 18.0 | 0.632 |
| bench/perf/bigfloat/sqrt | 14.4 | 10.9 | 0.760 |
| bench/perf/bigfloat/text | 36.2 | 34.2 | 0.943 |
| bench/perf/bigfloat/parse | 24.3 | 13.1 | 0.541 |
| bench/perf/bigrat/none (under 5 ms: startup) | 1.5 | 1.1 | 0.711 |
| bench/perf/bigrat/add | 151.9 | 130.9 | 0.860 |
| bench/perf/bigrat/mul | 243.2 | 235.8 | 0.971 |
| bench/perf/bigrat/quo | 75.0 | 60.9 | 0.811 |
| bench/perf/bigrat/cmp | 25.4 | 2.3 | 0.091 |
| bench/perf/bigrat/tofloat | 43.9 | 23.1 | 0.525 |
| bench/perf/bigrat/text | 24.8 | 21.1 | 0.856 |
| bench/perf/bigrat/parse | 46.5 | 39.4 | 0.842 |
