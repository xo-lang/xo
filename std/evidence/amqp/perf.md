kind: perf
module: amqp
result: pass
commit: 76ad5ee8b
source: a5bc9dd429911497e31e35f42a659f33b4139c4ac979259f287607eafa470969
date: 2026-12-10
host: darwin/arm64
arch: darwin/arm64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" amqp
measure: 3 cases of 1 twin directories, worst Xo / Go 0.876 over the cases above 5 ms (Proven at or under 1.05), 27s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/amqp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/amqp/none (under 5 ms: startup) | 4.7 | 2.9 | 0.615 |
| bench/perf/amqp/encode | 202.5 | 178.4 | 0.876 |
| bench/perf/amqp/decode | 190.1 | 160.6 | 0.838 |
