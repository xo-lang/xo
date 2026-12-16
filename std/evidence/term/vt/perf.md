kind: perf
module: term/vt
result: pass
commit: 2fb07ef7a
source: 7cc695bbb14c7bdf163b442fc270cd1661714a96832b4067cc254732cb95b5c1
date: 2026-12-16
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" term/vt
measure: 4 cases of 1 twin directories, worst Xo / Go 0.930 over the cases above 5 ms (Proven at or under 1.05), 22s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/termvt, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/termvt/none (under 5 ms: startup) | 2.4 | 1.1 | 0.475 |
| bench/perf/termvt/paint | 48.6 | 45.2 | 0.930 |
| bench/perf/termvt/scroll | 160.1 | 96.1 | 0.601 |
| bench/perf/termvt/clusters | 81.4 | 50.0 | 0.617 |
