kind: perf
module: image
result: pass
commit: 595c746f0
source: 3d610c6b06d2030aee7703b57d65a88b386e2624af83df7ca13114c986763959
date: 2026-12-11
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" image
measure: 6 cases of 1 twin directories, worst Xo / Go 0.976 over the cases above 5 ms (Proven at or under 1.05), 11s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/image, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/image/over | 25.2 | 24.5 | 0.976 |
| bench/perf/image/src | 25.5 | 22.5 | 0.876 |
| bench/perf/image/gray | 18.5 | 13.4 | 0.720 |
| bench/perf/image/none | 13.2 | 10.3 | 0.779 |
| bench/perf/image/copy | 13.6 | 10.6 | 0.769 |
| bench/perf/image/set | 50.6 | 42.6 | 0.840 |
