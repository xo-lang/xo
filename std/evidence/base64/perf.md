kind: perf
module: base64
result: pass
commit: 5bfb6c066
source: 9887319486586c871f5ac58de2e8ad4230279c8e16e7596469a2fe17c1ceca46
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" base64
measure: 3 cases of 1 twin directories, worst Xo / Go 0.849 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/base64, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/base64/encode | 71.0 | 44.7 | 0.634 |
| bench/perf/base64/decode | 55.8 | 47.7 | 0.849 |
| bench/perf/base64/none | 12.3 | 5.5 | 0.446 |
