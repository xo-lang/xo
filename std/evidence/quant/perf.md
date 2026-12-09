kind: perf
module: quant
result: fail
commit: 5a37c05c1
source: 5a8e8fe509e2ba64999e86f54261a4e4f6ad7b11d7ff7099f0162847cde4571b
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" quant
measure: 5 cases of 1 twin directories, worst Xo / Go 3.148 over the cases above 5 ms (Proven at or under 1.05), 14s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/quant, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/quant/none (under 5 ms: startup) | 2.7 | 4.3 | 1.653 |
| bench/perf/quant/encode | 29.3 | 26.9 | 0.911 |
| bench/perf/quant/decode_e4m3 | 14.5 | 45.6 | 3.148 |
| bench/perf/quant/decode_e5m2 | 16.1 | 27.2 | 1.691 |
| bench/perf/quant/roundtrip | 67.2 | 70.9 | 1.055 |

blocked: the remaining gap is codegen, tracked as xw #1872 (the Float32
f64 round trip in e4m3_value's inlined decode, and the BytesBuilder
write_byte loop in the none row); no std change is waiting here.
