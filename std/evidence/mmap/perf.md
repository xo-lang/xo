kind: perf
module: mmap
result: fail
commit: fce4befd6
source: 311074c7b4cd7d4a2b2d3a52b00f91581df473be7c09077355b96cd95b0af5ff
date: 2026-12-09
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" mmap
measure: 4 cases of 1 twin directories, worst Xo / Go 1.195 over the cases above 5 ms (Proven at or under 1.05), 7s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/mmap, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/mmap/none | 20.3 | 21.4 | 1.056 |
| bench/perf/mmap/pages | 20.0 | 21.3 | 1.068 |
| bench/perf/mmap/views | 19.9 | 21.2 | 1.055 |
| bench/perf/mmap/churn | 20.8 | 24.9 | 1.195 |
