kind: perf
module: amqptest
result: pass
commit: 31f6ed7cd
source: 8be89d2a17804e1dceab0f4ccc2ebb36cf1e278fbda5f38fe8385a82d2b8559f
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" amqptest
measure: 3 cases of 1 twin directories, worst Xo / Go 0.533 over the cases above 5 ms (Proven at or under 1.05), 39s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/amqptest, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/amqptest/none | 6.3 | 3.4 | 0.533 |
| bench/perf/amqptest/pipe | 365.9 | 121.3 | 0.332 |
| bench/perf/amqptest/pubsub | 311.8 | 108.3 | 0.366 |
