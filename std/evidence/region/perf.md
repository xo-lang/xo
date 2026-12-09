kind: perf
module: region
result: fail
commit: deafb1c27
source: d720c8a2dcc8a4d8ec6d912cb203ef36d16bb4e125663a0dfc8dd5d7eb573131
date: 2026-12-09
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" region
measure: 4 cases of 1 twin directories, worst Xo / Go 1.061 over the cases above 5 ms (Proven at or under 1.05), 30s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/region, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/region/none | 101.7 | 101.0 | 0.993 |
| bench/perf/region/map | 102.0 | 101.7 | 0.994 |
| bench/perf/region/scalar | 123.5 | 131.1 | 1.061 |
| bench/perf/region/view | 114.0 | 115.5 | 1.008 |

scalar is the one case over the bar (1.061 here; 1.099 on a loaded
darwin/arm64). The decode's byte assembly already folds to one unaligned
load (`xo asm bench/perf/region`: `ldr w0, [x9, x12]`); the cost is the
accessor's check chain around it, one word load behind about five checks
and a chunk indirection, against Go's slice bounds check and one load.
Filed as #1888 (compiler check merging or a checked word-load primitive),
to be measured there by callgrind.
