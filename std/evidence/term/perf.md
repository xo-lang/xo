kind: perf
module: term
result: pass
commit: e70a24785
source: f996fa34d019c313c4095e640f7b59151e093b034db7a93efc69b9d5a0412f02
date: 2026-12-14
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" term
measure: 7 cases of 2 twin directories, worst Xo / Go 1.017 over the cases above 5 ms (Proven at or under 1.05), 25s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/term, bench/perf/termline, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/term/none (under 5 ms: startup) | 2.2 | 1.4 | 0.661 |
| bench/perf/term/tty | 77.3 | 68.8 | 0.883 |
| bench/perf/term/paint | 28.3 | 22.5 | 0.763 |
| bench/perf/term/strip | 27.4 | 14.5 | 0.558 |
| bench/perf/termline/none (under 5 ms: startup) | 4.7 | 1.9 | 0.411 |
| bench/perf/termline/type | 38.5 | 37.9 | 0.987 |
| bench/perf/termline/wrap | 38.2 | 38.8 | 1.017 |
