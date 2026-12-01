kind: perf
module: base32
result: pass
commit: 35bd68b75
source: ef021aa0b7f5a9e61c1bdfeb381377f55fd505f8434b66e4357ce139689c7224
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" base32
measure: 3 cases of 1 twin directories, worst Xo / Go 0.702 over the cases above 5 ms (Proven at or under 1.05), 15s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/base32, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/base32/encode | 79.2 | 55.4 | 0.702 |
| bench/perf/base32/decode | 164.7 | 98.5 | 0.596 |
| bench/perf/base32/none | 12.2 | 5.7 | 0.467 |
