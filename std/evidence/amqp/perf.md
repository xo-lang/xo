kind: perf
module: amqp
result: pass
commit: 31f6ed7cd
source: 525fa58792de8020090129063db33d7d81076bffc8e7c255884fdedb8933ba0d
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from darwin/arm64 (darwin/arm64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" amqp
measure: 3 cases of 1 twin directories, worst Xo / Go 0.842 over the cases above 5 ms (Proven at or under 1.05), 32s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/amqp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/amqp/none (under 5 ms: startup) | 2.2 | 1.2 | 0.574 |
| bench/perf/amqp/encode | 267.0 | 191.9 | 0.721 |
| bench/perf/amqp/decode | 221.1 | 186.1 | 0.842 |
