kind: perf
module: float16
result: pass
commit: 135507d91
source: aa4867401d4595c564f1b75283bae708d9ed236973e71df98e6d7f1517944984
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" float16
measure: 5 cases of 1 twin directories, worst Xo / Go 0.945 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/float16, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/float16/none | 17.9 | 16.7 | 0.945 |
| bench/perf/float16/half_widen | 28.5 | 23.4 | 0.812 |
| bench/perf/float16/half_narrow | 26.4 | 23.8 | 0.903 |
| bench/perf/float16/bf16_widen | 24.8 | 21.1 | 0.840 |
| bench/perf/float16/bf16_narrow | 23.4 | 20.9 | 0.910 |
