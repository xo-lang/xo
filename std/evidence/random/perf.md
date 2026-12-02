kind: perf
module: random
result: pass
commit: 4c228b8fb
source: 15e5a4744726f53cd5b6ce3c16178cbb26dae015d854da9a77cd551d32d45cc0
date: 2026-12-02
host: linux/arm64 host 2
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/arm64 host 2" random
measure: 6 cases of 1 twin directories, worst Xo / Go 0.787 over the cases above 5 ms (Proven at or under 1.05), 22s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/random, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go | Go package math ms (decision 0721) |
|---|---|---|---|---|
| bench/perf/random/none (under 5 ms: startup) | 0.4 | 0.4 | 0.869 | |
| bench/perf/random/normal | 8.6 | 4.7 | 0.535 | |
| bench/perf/random/exp | 6.6 | 4.4 | 0.675 | |
| bench/perf/random/perm | 13.2 | 9.4 | 0.705 | |
| bench/perf/random/zipf | 25.6 | 20.2 | 0.787 | 19.5 |
| bench/perf/random/draw | 217.6 | 142.9 | 0.663 | |
