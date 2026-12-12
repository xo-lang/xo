kind: perf
module: log
result: pass
commit: 576da87ed
source: f5720aab29fa2ac6dc84e480153ddac0ff04db0fbf2d3e027717335181fdb36a
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" log
measure: 4 cases of 1 twin directories, worst Xo / Go 0.962 over the cases above 5 ms (Proven at or under 1.05), 27s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/log, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/log/none (under 5 ms: startup) | 1.5 | 1.5 | 0.997 |
| bench/perf/log/filtered | 8.6 | 1.3 | 0.157 |
| bench/perf/log/text | 130.8 | 122.9 | 0.940 |
| bench/perf/log/json | 123.0 | 118.3 | 0.962 |
