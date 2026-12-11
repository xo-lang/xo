kind: perf
module: amqptest
result: pass
commit: 71626f09e
source: 145eea68c508a7282c044603b4d7136c7a7dbf5857763eed5c77a75953fdf1bc
date: 2026-12-11
host: darwin/arm64
arch: darwin/arm64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" amqptest
measure: 3 cases of 1 twin directories, worst Xo / Go 0.775 over the cases above 5 ms (Proven at or under 1.05), 19s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/amqptest, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/amqptest/none | 6.5 | 5.0 | 0.775 |
| bench/perf/amqptest/pipe | 128.0 | 80.9 | 0.651 |
| bench/perf/amqptest/pubsub | 123.4 | 82.2 | 0.660 |
