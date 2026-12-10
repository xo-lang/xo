kind: perf
module: cbor
result: pass
commit: 76ad5ee8b
source: 6782c429e173629955e95f6170fbf7cdcbf62147f5a8a41ae47d6049494bd434
date: 2026-12-10
host: darwin/arm64
arch: darwin/arm64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" cbor
measure: 6 cases of 1 twin directories, worst Xo / Go 0.858 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/cbor, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/cbor/none (under 5 ms: startup) | 3.3 | 2.8 | 0.848 |
| bench/perf/cbor/decode | 21.4 | 10.1 | 0.474 |
| bench/perf/cbor/encode | 15.8 | 5.7 | 0.361 |
| bench/perf/cbor/canon | 20.0 | 6.3 | 0.310 |
| bench/perf/cbor/udecode | 13.6 | 11.7 | 0.858 |
| bench/perf/cbor/umarshal | 6.4 | 4.7 | 0.739 |
