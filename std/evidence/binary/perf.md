kind: perf
module: binary
result: pass
commit: 30d2e406a
source: 99f81dd8c36831039e201982575cb0559c17302debb88aa1eda740ad9408a2b3
date: 2026-12-09
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" binary
measure: 3 cases of 1 twin directories, worst Xo / Go 0.929 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/binary, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/binary/none (under 5 ms: startup) | 2.3 | 1.8 | 0.747 |
| bench/perf/binary/fixed | 34.8 | 32.4 | 0.929 |
| bench/perf/binary/varint | 34.9 | 30.8 | 0.892 |
