kind: perf
module: float16
result: pass
commit: 68f3361fc
source: 7406ddd9cb8a60f04d3da838ecce0ef4da2a1fe843d96fe79352561a2417e548
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" float16
measure: 5 cases of 1 twin directories, worst Xo / Go 0.893 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/float16, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/float16/none | 18.5 | 16.6 | 0.893 |
| bench/perf/float16/half_widen | 29.0 | 22.9 | 0.796 |
| bench/perf/float16/half_narrow | 27.2 | 23.4 | 0.862 |
| bench/perf/float16/bf16_widen | 25.8 | 21.2 | 0.810 |
| bench/perf/float16/bf16_narrow | 24.3 | 20.9 | 0.860 |
