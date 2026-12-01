kind: perf
module: float16
result: pass
commit: 35bd68b75
source: e404dad83b3ff566c944b9e8e11289f4fb23936843e07453c7efe29a7ddebf2b
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" float16
measure: 5 cases of 1 twin directories, worst Xo / Go 1.041 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/float16, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/float16/none | 17.7 | 17.0 | 0.958 |
| bench/perf/float16/half_widen | 28.6 | 26.1 | 0.911 |
| bench/perf/float16/half_narrow | 26.3 | 27.0 | 1.028 |
| bench/perf/float16/bf16_widen | 24.8 | 23.2 | 0.938 |
| bench/perf/float16/bf16_narrow | 23.8 | 24.7 | 1.041 |
