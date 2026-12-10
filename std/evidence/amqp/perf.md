kind: perf
module: amqp
result: pass
commit: f3cbc8212
source: e0b75c29301cf8200cd3ef5b58c8ab991911e2c00aff890664b3f328bee2d0fa
date: 2026-12-10
host: darwin/arm64
arch: darwin/arm64
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" amqp
measure: 3 cases of 1 twin directories, worst Xo / Go 0.890 over the cases above 5 ms (Proven at or under 1.05), 29s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/amqp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/amqp/none | 5.6 | 3.7 | 0.649 |
| bench/perf/amqp/encode | 226.1 | 197.9 | 0.870 |
| bench/perf/amqp/decode | 192.6 | 172.9 | 0.890 |
