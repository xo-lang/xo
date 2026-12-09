kind: perf
module: binary
result: pass
commit: 40d83212f
source: 99f81dd8c36831039e201982575cb0559c17302debb88aa1eda740ad9408a2b3
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" binary
measure: 3 cases of 1 twin directories, worst Xo / Go 0.740 over the cases above 5 ms (Proven at or under 1.05), 8s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/binary, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/binary/none (under 5 ms: startup) | 2.3 | 1.9 | 0.832 |
| bench/perf/binary/fixed | 34.7 | 19.2 | 0.552 |
| bench/perf/binary/varint | 35.2 | 26.1 | 0.740 |
