kind: perf
module: norm
result: pass
commit: 68f3361fc
source: 8951420b3aa09be04c47db77c2191180e395d5084916f6b62102331ef778ce4f
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" norm
measure: 5 cases of 1 twin directories, worst Xo / Go 0.772 over the cases above 5 ms (Proven at or under 1.05), 25s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/norm, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/norm/none | 6.9 | 3.6 | 0.520 |
| bench/perf/norm/ascii | 8.9 | 4.8 | 0.528 |
| bench/perf/norm/nfc | 88.7 | 51.3 | 0.581 |
| bench/perf/norm/nfd | 123.7 | 95.6 | 0.772 |
| bench/perf/norm/nfkc | 124.2 | 77.1 | 0.621 |
