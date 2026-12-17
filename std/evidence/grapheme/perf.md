kind: perf
module: grapheme
result: pass
commit: 02975987d
source: 7f15aa467b2e6f2323561aebd0c9169579c2b57e8cff59113ead531713f4aa80
date: 2026-12-11
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" grapheme
measure: 5 cases of 1 twin directories, worst Xo / Go 0.840 over the cases above 5 ms (Proven at or under 1.05), 31s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/grapheme, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/grapheme/none | 6.4 | 4.1 | 0.637 |
| bench/perf/grapheme/ascii | 76.6 | 18.4 | 0.240 |
| bench/perf/grapheme/count | 175.0 | 105.9 | 0.606 |
| bench/perf/grapheme/clusters | 118.8 | 46.2 | 0.390 |
| bench/perf/grapheme/width | 175.1 | 146.8 | 0.840 |
