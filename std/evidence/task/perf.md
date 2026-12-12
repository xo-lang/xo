kind: perf
module: task
result: pass
commit: 08df96229
source: 6babe2f4890c18809ac9e94e695cd3453f0b035eb26e4974a8250c2adddfec9e
date: 2026-12-12
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" task
measure: 4 cases of 1 twin directories, worst Xo / Go 0.556 over the cases above 5 ms (Proven at or under 1.05), 13s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/task, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/task/none (under 5 ms: startup) | 1.4 | 1.1 | 0.826 |
| bench/perf/task/map | 84.4 | 42.1 | 0.502 |
| bench/perf/task/once (under 5 ms: startup) | 2.9 | 2.4 | 0.870 |
| bench/perf/task/sem | 56.5 | 31.3 | 0.556 |
