kind: perf
module: binary
result: pass
commit: 35bd68b75
source: 02147b7cb939d66e0697a2161aa78b96c96d22ade23a0fb28e81e1aa120ded1a
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" binary
measure: 3 cases of 1 twin directories, worst Xo / Go 0.878 over the cases above 5 ms (Proven at or under 1.05), 7s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/binary, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/binary/none (under 5 ms: startup) | 2.3 | 1.9 | 0.833 |
| bench/perf/binary/fixed | 34.4 | 22.4 | 0.640 |
| bench/perf/binary/varint | 34.6 | 30.2 | 0.878 |
