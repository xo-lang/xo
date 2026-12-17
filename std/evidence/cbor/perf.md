kind: perf
module: cbor
result: pass
commit: f7ee6fc14
source: d6974e9cc43875f89dd3d6de7860f7ff56c7531c5e7cd8e7f473ba8d9d77f3a2
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
replaces: a row from darwin/arm64 (darwin/arm64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" cbor
measure: 6 cases of 1 twin directories, worst Xo / Go 0.800 over the cases above 5 ms (Proven at or under 1.05), 12s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/cbor, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/cbor/none (under 5 ms: startup) | 1.9 | 1.2 | 0.625 |
| bench/perf/cbor/decode | 26.9 | 9.3 | 0.342 |
| bench/perf/cbor/encode | 17.6 | 4.7 | 0.263 |
| bench/perf/cbor/canon | 23.4 | 5.0 | 0.213 |
| bench/perf/cbor/udecode | 15.4 | 12.4 | 0.800 |
| bench/perf/cbor/umarshal | 6.9 | 3.5 | 0.510 |
