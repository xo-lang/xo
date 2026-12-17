kind: perf
module: amqptest
result: pass
commit: f7ee6fc14
source: ebc5df7b45817d2811efa02ebdb9074c35910f4af7d2d774918076de725a0c0f
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
replaces: a row from darwin/arm64 (darwin/arm64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" amqptest
measure: 3 cases of 1 twin directories, worst Xo / Go 0.664 over the cases above 5 ms (Proven at or under 1.05), 40s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/amqptest, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/amqptest/none | 6.4 | 3.4 | 0.514 |
| bench/perf/amqptest/pipe | 364.5 | 107.1 | 0.296 |
| bench/perf/amqptest/pubsub | 310.1 | 202.4 | 0.664 |
