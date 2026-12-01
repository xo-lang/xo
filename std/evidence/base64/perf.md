kind: perf
module: base64
result: pass
commit: 35bd68b75
source: 9887319486586c871f5ac58de2e8ad4230279c8e16e7596469a2fe17c1ceca46
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" base64
measure: 3 cases of 1 twin directories, worst Xo / Go 0.875 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/base64, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/base64/encode | 72.2 | 45.5 | 0.631 |
| bench/perf/base64/decode | 56.5 | 49.5 | 0.875 |
| bench/perf/base64/none | 12.6 | 5.7 | 0.463 |
