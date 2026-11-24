kind: perf
module: gguf
result: pass
commit: 053e014ac
source: e7e1dc2d05b91be8abcb63bc2c228651729e02e9ff43536f93c948189b376887
date: 2026-11-24
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" gguf
measure: 3 cases of 1 twin directories, worst Xo / Go 0.759 over the cases above 5 ms (Proven at or under 1.05), 20s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/gguf, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/gguf/none | 52.3 | 29.0 | 0.568 |
| bench/perf/gguf/load | 291.8 | 80.9 | 0.279 |
| bench/perf/gguf/scan | 60.1 | 44.5 | 0.759 |
