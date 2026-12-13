kind: perf
module: testing
result: pass
commit: 5357dd240
source: f4b9a5ba4209cce2a1fbe88ad36d023cca67346f57150825268d82f57f6a2417
date: 2026-12-13
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" testing
measure: 1 cases of 1 twin directories, worst Xo / Go 0.253 over the cases above 5 ms (Proven at or under 1.05), 11s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/testing, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/testing | 181.5 | 46.4 | 0.253 |
