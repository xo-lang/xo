kind: perf
module: ndarray
result: pass
commit: 9dbe79144
source: 74325cd5f0373019f136462fab9bd8380d56c3dfee101886c6e6900efb4788e7
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" ndarray
measure: 4 cases of 1 twin directories, worst Xo / Go 0.977 over the cases above 5 ms (Proven at or under 1.05), 10s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/ndarray, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/ndarray/none | 5.8 | 5.6 | 0.977 |
| bench/perf/ndarray/add | 8.7 | 8.5 | 0.969 |
| bench/perf/ndarray/mul | 8.7 | 8.4 | 0.967 |
| bench/perf/ndarray/sum | 6.5 | 6.1 | 0.962 |
