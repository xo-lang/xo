kind: perf
module: amqp
result: pass
commit: 68f3361fc
source: f72ba138e02d85bde21430d259ab903e5ff7f44d913170c82062081923a5ffb6
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
replaces: a row from darwin/arm64 (darwin/arm64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" amqp
measure: 3 cases of 1 twin directories, worst Xo / Go 0.737 over the cases above 5 ms (Proven at or under 1.05), 35s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/amqp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/amqp/none (under 5 ms: startup) | 2.3 | 1.1 | 0.484 |
| bench/perf/amqp/encode | 307.4 | 196.9 | 0.642 |
| bench/perf/amqp/decode | 245.0 | 180.4 | 0.737 |
