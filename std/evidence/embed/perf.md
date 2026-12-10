kind: perf
module: embed
result: pass
commit: c8d39f952
source: 25038632f22a1ce8a5fd97eda6ce0c98e93ac5e75066e9197300ca47eb62b083
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" embed
measure: 4 cases of 1 twin directories, worst Xo / Go 0.478 over the cases above 5 ms (Proven at or under 1.05), 35s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/embed, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/embed/none (under 5 ms: startup) | 1.5 | 1.3 | 0.850 |
| bench/perf/embed/read | 307.0 | 144.9 | 0.472 |
| bench/perf/embed/text | 302.8 | 145.3 | 0.478 |
| bench/perf/embed/sub | 72.7 | 30.8 | 0.424 |
