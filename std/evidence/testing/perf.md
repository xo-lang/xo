kind: perf
module: testing
result: pass
commit: 409fedb3b
source: 9071ddc2f4e7471efbef94681ca55d73646f1c870295a86a9bba1b66f70437fc
date: 2026-12-15
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" testing
measure: 1 cases of 1 twin directories, worst Xo / Go 0.307 over the cases above 5 ms (Proven at or under 1.05), 12s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/testing, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/testing | 188.1 | 58.4 | 0.307 |
