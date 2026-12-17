kind: perf
module: sse
result: pass
commit: 31f6ed7cd
source: bab97d5b28ad0ca3bd7b6fc13c5e5df6795ac1e7e104238ab082064e13ddab8b
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" sse
measure: 3 cases of 1 twin directories, worst Xo / Go 0.913 over the cases above 5 ms (Proven at or under 1.05), 15s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/sse, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/sse/none (under 5 ms: startup) | 2.2 | 1.2 | 0.567 |
| bench/perf/sse/encode | 23.0 | 21.3 | 0.913 |
| bench/perf/sse/parse | 140.4 | 125.2 | 0.892 |
