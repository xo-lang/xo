kind: perf
module: metrics
result: pass
commit: 5bc100489
source: 43deccfbd5aefe042b470d8d10366733eaf93490d93a8760a55e5b1840392406
date: 2026-12-12
host: linux/arm64 host 2
arch: linux/arm64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/arm64 host 2" metrics
measure: 6 cases of 1 twin directories, worst Xo / Go 0.805 over the cases above 5 ms (Proven at or under 1.05), 20s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/metrics, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/metrics/none (under 5 ms: startup) | 1.0 | 0.4 | 0.362 |
| bench/perf/metrics/counter | 62.6 | 46.3 | 0.726 |
| bench/perf/metrics/histogram | 67.7 | 53.6 | 0.792 |
| bench/perf/metrics/counterheld (under 5 ms: startup) | 4.0 | 3.1 | 0.783 |
| bench/perf/metrics/histogramheld | 24.7 | 19.9 | 0.805 |
| bench/perf/metrics/scrape | 98.6 | 65.4 | 0.666 |
