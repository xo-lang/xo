kind: perf
module: term
result: pass
commit: 10f7deb54
source: 24c1c521940148c9539aa921f0ed8dd8c63788aa14361faf5acafd5d72849674
date: 2026-12-15
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" term
measure: 7 cases of 2 twin directories, worst Xo / Go 1.005 over the cases above 5 ms (Proven at or under 1.05), 21s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/term, bench/perf/termline, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/term/none (under 5 ms: startup) | 1.7 | 1.1 | 0.669 |
| bench/perf/term/tty | 69.7 | 62.6 | 0.897 |
| bench/perf/term/paint | 21.5 | 17.8 | 0.820 |
| bench/perf/term/strip | 19.4 | 10.7 | 0.563 |
| bench/perf/termline/none (under 5 ms: startup) | 4.8 | 1.8 | 0.364 |
| bench/perf/termline/type | 35.2 | 34.5 | 0.982 |
| bench/perf/termline/wrap | 35.9 | 36.1 | 1.005 |
