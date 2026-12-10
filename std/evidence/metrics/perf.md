kind: perf
module: metrics
result: pass
commit: 31f6ed7cd
source: 84a6359c058a08d70f033b824b6cbefba98095b7cc4cf08906484d00fb0aa686
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" metrics
measure: 6 cases of 1 twin directories, worst Xo / Go 0.902 over the cases above 5 ms (Proven at or under 1.05), 29s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/metrics, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/metrics/none (under 5 ms: startup) | 3.2 | 1.2 | 0.393 |
| bench/perf/metrics/counter | 92.7 | 83.4 | 0.902 |
| bench/perf/metrics/histogram | 99.1 | 85.9 | 0.863 |
| bench/perf/metrics/counterheld | 16.6 | 13.5 | 0.811 |
| bench/perf/metrics/histogramheld | 45.5 | 36.1 | 0.792 |
| bench/perf/metrics/scrape | 149.3 | 92.0 | 0.617 |
