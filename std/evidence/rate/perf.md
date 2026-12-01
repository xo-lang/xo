kind: perf
module: rate
result: pass
commit: 429b479da
source: eede7c3d501b5b87715b454ed321faf04dd5b4afd759c33507da498fbf2ebc01
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" rate
measure: 2 cases of 1 twin directories, worst Xo / Go 0.909 over the cases above 5 ms (Proven at or under 1.05), 23s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/rate, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/rate/none (under 5 ms: startup) | 4.5 | 3.5 | 0.767 |
| bench/perf/rate/allow | 318.7 | 289.4 | 0.909 |
