kind: perf
module: image
result: pass
commit: 31f6ed7cd
source: c9304a80cdddd119bf037d9fe9b247d030ceeba9efbce138e995c5297aa9df04
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" image
measure: 6 cases of 1 twin directories, worst Xo / Go 0.972 over the cases above 5 ms (Proven at or under 1.05), 11s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/image, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/image/over | 25.3 | 24.6 | 0.972 |
| bench/perf/image/src | 25.5 | 22.4 | 0.869 |
| bench/perf/image/gray | 18.6 | 13.8 | 0.735 |
| bench/perf/image/none | 13.5 | 10.2 | 0.766 |
| bench/perf/image/copy | 13.8 | 10.4 | 0.757 |
| bench/perf/image/set | 51.4 | 43.6 | 0.851 |
