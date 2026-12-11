kind: perf
module: metrics
result: pass
commit: 391c8c3f4
source: d89db2b9c026c6e6e94fe4e1c52cf3e3d7a8024d67c07b19994738a0b0b01dcf
date: 2026-12-11
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" metrics
measure: 6 cases of 1 twin directories, worst Xo / Go 0.917 over the cases above 5 ms (Proven at or under 1.05), 28s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/metrics, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/metrics/none (under 5 ms: startup) | 3.0 | 1.1 | 0.381 |
| bench/perf/metrics/counter | 87.0 | 79.9 | 0.917 |
| bench/perf/metrics/histogram | 96.0 | 82.8 | 0.859 |
| bench/perf/metrics/counterheld | 16.7 | 13.7 | 0.815 |
| bench/perf/metrics/histogramheld | 45.2 | 36.1 | 0.798 |
| bench/perf/metrics/scrape | 148.9 | 89.3 | 0.600 |
