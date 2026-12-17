kind: perf
module: trace
result: pass
commit: 31f6ed7cd
source: e74b3bbdf96e4e4c413cefd67d8150cab438eee0cb53d640060430d401a47b6c
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" trace
measure: 4 cases of 1 twin directories, worst Xo / Go 0.921 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/trace, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/trace/none (under 5 ms: startup) | 4.9 | 3.6 | 0.738 |
| bench/perf/trace/record | 32.0 | 19.2 | 0.563 |
| bench/perf/trace/span | 26.3 | 24.3 | 0.921 |
| bench/perf/trace/read | 18.1 | 5.2 | 0.282 |
