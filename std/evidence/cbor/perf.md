kind: perf
module: cbor
result: pass
commit: 2ecfc7cfc
source: 74f71c37880099ad3882510e250937120e536eee1b61186474cf3d49b2178664
date: 2026-12-17
host: darwin/arm64
arch: darwin/arm64
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" cbor
measure: 6 cases of 1 twin directories, worst Xo / Go 0.914 over the cases above 5 ms (Proven at or under 1.05), 10s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/cbor, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/cbor/none (under 5 ms: startup) | 4.0 | 3.3 | 0.833 |
| bench/perf/cbor/decode | 23.3 | 10.9 | 0.470 |
| bench/perf/cbor/encode | 16.8 | 6.2 | 0.369 |
| bench/perf/cbor/canon | 21.2 | 6.6 | 0.314 |
| bench/perf/cbor/udecode | 14.7 | 13.5 | 0.914 |
| bench/perf/cbor/umarshal | 7.2 | 5.2 | 0.721 |
