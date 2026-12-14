kind: perf
module: regexp
result: pass
commit: 90ac583a5
source: 2bfffc1be6c81c60d1eb43d45637a43e00de1d593a6bb4b54143ce2b34cb1824
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" regexp
measure: 6 cases of 1 twin directories, worst Xo / Go 0.933 over the cases above 5 ms (Proven at or under 1.05), 24s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/regexp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/regexp/none (under 5 ms: startup) | 2.0 | 1.3 | 0.663 |
| bench/perf/regexp/compile | 114.6 | 65.7 | 0.575 |
| bench/perf/regexp/match | 53.3 | 49.8 | 0.933 |
| bench/perf/regexp/find_all | 99.3 | 69.7 | 0.700 |
| bench/perf/regexp/replace_all | 69.9 | 58.1 | 0.831 |
| bench/perf/regexp/captures | 11.4 | 9.5 | 0.844 |
