kind: perf
module: tls
result: pass
commit: e9131131a
source: f035a177ab024aa9f51932fc8a0f7626e8e81862c612e44ba2be44dcc7fbd675
date: 2026-12-13
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" tls
measure: 2 cases of 1 twin directories, worst Xo / Go 0.882 over the cases above 5 ms (Proven at or under 1.05), 12m24s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/tlsloop, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/tlsloop/small | 4883.4 | 4314.0 | 0.882 |
| bench/perf/tlsloop/big | 8574.0 | 6041.2 | 0.705 |
