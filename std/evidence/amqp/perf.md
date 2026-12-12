kind: perf
module: amqp
result: pass
commit: 0b772d824
source: b648909ec65b26e375bcb81c013c9a9165b3a72c3d397b4b8b18c16517fccdb3
date: 2026-12-12
host: darwin/arm64
arch: darwin/arm64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" amqp
measure: 3 cases of 1 twin directories, worst Xo / Go 0.876 over the cases above 5 ms (Proven at or under 1.05), 27s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/amqp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/amqp/none (under 5 ms: startup) | 4.7 | 3.0 | 0.641 |
| bench/perf/amqp/encode | 213.4 | 181.5 | 0.875 |
| bench/perf/amqp/decode | 179.9 | 157.5 | 0.876 |
