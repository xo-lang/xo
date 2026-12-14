kind: perf
module: idna
result: pass
commit: eb049482f
source: 434b231ceb57e7a7f739eae46864dca522c812bab6c1107c28408902363df10f
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" idna
measure: 8 cases of 1 twin directories, worst Xo / Go 0.828 over the cases above 5 ms (Proven at or under 1.05), 15s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/idna, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/idna/none (under 5 ms: startup) | 1.5 | 1.1 | 0.708 |
| bench/perf/idna/ascii | 26.4 | 14.0 | 0.528 |
| bench/perf/idna/mixed | 24.5 | 20.5 | 0.828 |
| bench/perf/idna/long | 7.4 | 5.4 | 0.724 |
| bench/perf/idna/map | 6.5 | 4.1 | 0.630 |
| bench/perf/idna/nfcmap | 17.5 | 6.9 | 0.393 |
| bench/perf/idna/enc | 11.8 | 8.5 | 0.715 |
| bench/perf/idna/dec | 17.0 | 13.4 | 0.794 |
