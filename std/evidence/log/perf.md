kind: perf
module: log
result: pass
commit: 31f6ed7cd
source: 023a94048850c20939166c1228f22b0477074a229dd4fbbd16b95f22d18013c4
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" log
measure: 4 cases of 1 twin directories, worst Xo / Go 0.988 over the cases above 5 ms (Proven at or under 1.05), 28s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/log, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/log/none (under 5 ms: startup) | 1.6 | 1.7 | 1.034 |
| bench/perf/log/filtered | 8.4 | 1.5 | 0.174 |
| bench/perf/log/text | 135.5 | 128.1 | 0.943 |
| bench/perf/log/json | 126.4 | 124.7 | 0.988 |
