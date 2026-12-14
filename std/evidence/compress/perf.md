kind: perf
module: compress
result: pass
commit: 9dbe79144
source: 27ff7c58afdefec5fd7c26661c49891a27aa93fb30ed822fdeb33dc6b0e17b91
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" compress
measure: 6 cases of 1 twin directories, worst Xo / Go 1.011 over the cases above 5 ms (Proven at or under 1.05), 1m43s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/compress, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/compress/none | 7.5 | 4.2 | 0.562 |
| bench/perf/compress/gzip | 629.8 | 636.8 | 1.011 |
| bench/perf/compress/gzip1 | 140.9 | 53.4 | 0.380 |
| bench/perf/compress/gunzip | 112.8 | 99.9 | 0.885 |
| bench/perf/compress/deflate | 631.9 | 627.5 | 0.993 |
| bench/perf/compress/inflate | 112.9 | 95.1 | 0.844 |
