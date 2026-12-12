kind: perf
module: testing
result: pass
commit: 32b11244c
source: 6de1e2a6321105f0e5a45ea5c385e05d3f95133a245878bebd11e90a619e0d17
date: 2026-12-12
host: darwin/arm64
arch: darwin/arm64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" testing
measure: 1 cases of 1 twin directories, worst Xo / Go 0.389 over the cases above 5 ms (Proven at or under 1.05), 8s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/testing, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/testing | 130.6 | 51.2 | 0.389 |
