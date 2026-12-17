kind: perf
module: metrics
result: pass
commit: 68f3361fc
source: 72c028485422b829d365ce7d740242764e600fcbf606b17cb9ebe4bd331e1d55
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 2 (linux/arm64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" metrics
measure: 6 cases of 1 twin directories, worst Xo / Go 0.949 over the cases above 5 ms (Proven at or under 1.05), 30s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/metrics, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/metrics/none (under 5 ms: startup) | 3.4 | 1.1 | 0.334 |
| bench/perf/metrics/counter | 88.2 | 83.5 | 0.949 |
| bench/perf/metrics/histogram | 97.4 | 82.1 | 0.845 |
| bench/perf/metrics/counterheld | 17.1 | 13.6 | 0.803 |
| bench/perf/metrics/histogramheld | 45.9 | 36.4 | 0.794 |
| bench/perf/metrics/scrape | 167.9 | 88.1 | 0.528 |
