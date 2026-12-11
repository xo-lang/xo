kind: perf
module: amqp
result: pass
commit: 578964898
source: 583ede704059e3e76cd19ecd41bcf9886c29ea9e45d6c7481640187d1807157c
date: 2026-12-11
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" amqp
measure: 3 cases of 1 twin directories, worst Xo / Go 0.896 over the cases above 5 ms (Proven at or under 1.05), 33s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/amqp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/amqp/none (under 5 ms: startup) | 2.0 | 1.1 | 0.572 |
| bench/perf/amqp/encode | 264.7 | 209.8 | 0.792 |
| bench/perf/amqp/decode | 220.6 | 197.2 | 0.896 |
