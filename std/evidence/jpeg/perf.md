kind: perf
module: jpeg
result: pass
commit: 429b479da
source: bd4bf20338c33af9f5b44ab4506d000e6a30de93e57dd9b05e7f01305551f661
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" jpeg
measure: 5 cases of 1 twin directories, worst Xo / Go 1.032 over the cases above 5 ms (Proven at or under 1.05), 30s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jpeg, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jpeg/decode | 104.3 | 107.4 | 1.032 |
| bench/perf/jpeg/rgba | 125.0 | 125.6 | 1.006 |
| bench/perf/jpeg/none (under 5 ms: startup) | 1.5 | 1.2 | 0.782 |
| bench/perf/jpeg/encode | 98.7 | 71.9 | 0.728 |
| bench/perf/jpeg/encrgba | 113.4 | 89.9 | 0.793 |
