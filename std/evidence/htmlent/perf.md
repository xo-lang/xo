kind: perf
module: htmlent
result: pass
commit: 409a73f86
source: 4f9a032d3b0a0ee5bf26a6615f0fe4876054f639cda3edb92e682393cb61a702
date: 2026-12-05
host: darwin/arm64 (macOS 27.2)
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64 (macOS 27.2)" htmlent
measure: 3 cases of 1 twin directories, worst Xo / Go 0.272 over the cases above 5 ms (Proven at or under 1.05), 10s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/htmlent, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/htmlent/hit | 56.2 | 8.3 | 0.149 |
| bench/perf/htmlent/miss | 105.5 | 28.7 | 0.272 |
| bench/perf/htmlent/none (under 5 ms: startup) | 2.8 | 2.5 | 0.890 |
