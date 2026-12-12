kind: perf
module: metrics
result: pass
commit: 576da87ed
source: 2cce72d6a607c95f2fafef89536252d0a859859312428990062853696bb07939
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" metrics
measure: 6 cases of 1 twin directories, worst Xo / Go 0.921 over the cases above 5 ms (Proven at or under 1.05), 29s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/metrics, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/metrics/none (under 5 ms: startup) | 3.0 | 1.1 | 0.380 |
| bench/perf/metrics/counter | 88.1 | 80.9 | 0.921 |
| bench/perf/metrics/histogram | 97.5 | 83.2 | 0.857 |
| bench/perf/metrics/counterheld | 17.0 | 13.8 | 0.811 |
| bench/perf/metrics/histogramheld | 45.4 | 36.4 | 0.804 |
| bench/perf/metrics/scrape | 151.3 | 89.5 | 0.594 |
