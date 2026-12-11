kind: perf
module: term
result: pass
commit: 576da87ed
source: f996fa34d019c313c4095e640f7b59151e093b034db7a93efc69b9d5a0412f02
date: 2026-12-11
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" term
measure: 7 cases of 2 twin directories, worst Xo / Go 1.027 over the cases above 5 ms (Proven at or under 1.05), 20s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/term, bench/perf/termline, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/term/none (under 5 ms: startup) | 1.4 | 1.1 | 0.794 |
| bench/perf/term/tty | 69.6 | 62.4 | 0.896 |
| bench/perf/term/paint | 20.5 | 17.9 | 0.876 |
| bench/perf/term/strip | 17.5 | 11.7 | 0.658 |
| bench/perf/termline/none (under 5 ms: startup) | 4.2 | 1.9 | 0.438 |
| bench/perf/termline/type | 33.8 | 33.5 | 0.989 |
| bench/perf/termline/wrap | 34.1 | 35.1 | 1.027 |
