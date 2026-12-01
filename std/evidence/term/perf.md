kind: perf
module: term
result: pass
commit: 429b479da
source: e0b07b1a47cddd494ac7685b743cfe9184d9bd336d7671f7f1d9945939f54619
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" term
measure: 7 cases of 2 twin directories, worst Xo / Go 1.048 over the cases above 5 ms (Proven at or under 1.05), 20s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/term, bench/perf/termline, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/term/none (under 5 ms: startup) | 1.5 | 1.2 | 0.782 |
| bench/perf/term/tty | 69.5 | 63.2 | 0.910 |
| bench/perf/term/paint | 20.4 | 21.0 | 1.019 |
| bench/perf/term/strip | 17.3 | 12.3 | 0.716 |
| bench/perf/termline/none (under 5 ms: startup) | 4.2 | 2.0 | 0.483 |
| bench/perf/termline/type | 34.4 | 34.8 | 1.013 |
| bench/perf/termline/wrap | 34.8 | 36.2 | 1.048 |
