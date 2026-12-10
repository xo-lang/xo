kind: perf
module: udp
result: pass
commit: 31f6ed7cd
source: a2c39785817fec24a3dd590e2bb52caee5ca97d87b860fa50d5f24947e7c80f6
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" udp
measure: 2 cases of 1 twin directories, worst Xo / Go 0.923 over the cases above 5 ms (Proven at or under 1.05), 41s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/udp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/udp/none (under 5 ms: startup) | 2.1 | 1.3 | 0.620 |
| bench/perf/udp/echo | 598.7 | 553.2 | 0.923 |
