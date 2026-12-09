kind: perf
module: quant
result: fail
commit: fce4befd6
source: db8b174a3cbc128ca6a606019bd8fecdfe8d44618cf24d39422afffa6d4b5961
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" quant
measure: 5 cases of 1 twin directories, worst Xo / Go 3.751 over the cases above 5 ms (Proven at or under 1.05), 14s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/quant, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/quant/none (under 5 ms: startup) | 2.8 | 4.2 | 1.608 |
| bench/perf/quant/encode | 29.5 | 27.0 | 0.917 |
| bench/perf/quant/decode_e4m3 | 14.3 | 53.5 | 3.751 |
| bench/perf/quant/decode_e5m2 | 15.8 | 32.4 | 2.053 |
| bench/perf/quant/roundtrip | 67.2 | 77.3 | 1.148 |
