kind: perf
module: float16
result: pass
commit: 466d2ba50
source: aa4867401d4595c564f1b75283bae708d9ed236973e71df98e6d7f1517944984
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" float16
measure: 5 cases of 1 twin directories, worst Xo / Go 0.956 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/float16, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/float16/none | 18.0 | 17.0 | 0.956 |
| bench/perf/float16/half_widen | 29.0 | 23.8 | 0.818 |
| bench/perf/float16/half_narrow | 26.6 | 24.0 | 0.902 |
| bench/perf/float16/bf16_widen | 25.4 | 21.7 | 0.850 |
| bench/perf/float16/bf16_narrow | 23.8 | 21.4 | 0.898 |
