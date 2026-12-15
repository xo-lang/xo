kind: perf
module: smtp
result: pass
commit: 28cc37dd4
source: 6496ce65c497bd64ee9be90404438611ad721621ef48d7db4ab0e1a88b3cb149
date: 2026-12-15
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" smtp
measure: 2 cases of 1 twin directories, worst Xo / Go 0.995 over the cases above 5 ms (Proven at or under 1.05), 49s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/smtp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/smtp/none (under 5 ms: startup) | 2.3 | 1.1 | 0.490 |
| bench/perf/smtp/send | 675.3 | 671.8 | 0.995 |
