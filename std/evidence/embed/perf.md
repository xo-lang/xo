kind: perf
module: embed
result: pass
commit: 429b479da
source: 3ec0d771d0898c3d983b5e0502938acd5f5a71a55adfd5dff95e71ab245c88ed
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" embed
measure: 4 cases of 1 twin directories, worst Xo / Go 0.479 over the cases above 5 ms (Proven at or under 1.05), 35s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/embed, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/embed/none (under 5 ms: startup) | 1.5 | 1.3 | 0.846 |
| bench/perf/embed/read | 305.6 | 144.2 | 0.472 |
| bench/perf/embed/text | 303.6 | 145.6 | 0.479 |
| bench/perf/embed/sub | 72.8 | 31.1 | 0.430 |
