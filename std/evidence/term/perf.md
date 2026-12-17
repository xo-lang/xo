kind: perf
module: term
result: pass
commit: 1952d7118
source: 47f3bcfd185adc5023efb36bd90cda554fdd62547192b1ec665810c19f0f8022
date: 2026-12-16
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" term
measure: 10 cases of 3 twin directories, worst Xo / Go 1.028 over the cases above 5 ms (Proven at or under 1.05), 38s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/term, bench/perf/termline, bench/perf/termvt, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/term/none (under 5 ms: startup) | 1.6 | 1.1 | 0.662 |
| bench/perf/term/tty | 69.6 | 62.4 | 0.894 |
| bench/perf/term/paint | 21.4 | 17.6 | 0.806 |
| bench/perf/term/strip | 19.5 | 12.2 | 0.619 |
| bench/perf/termline/none (under 5 ms: startup) | 4.8 | 1.7 | 0.364 |
| bench/perf/termline/type | 35.2 | 35.1 | 0.997 |
| bench/perf/termline/wrap | 35.6 | 36.7 | 1.028 |
| bench/perf/termvt/none (under 5 ms: startup) | 2.3 | 1.1 | 0.481 |
| bench/perf/termvt/paint | 48.7 | 45.0 | 0.921 |
| bench/perf/termvt/scroll | 159.2 | 97.2 | 0.611 |
