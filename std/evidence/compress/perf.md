kind: perf
module: compress
result: pass
commit: 02975987d
source: 27ff7c58afdefec5fd7c26661c49891a27aa93fb30ed822fdeb33dc6b0e17b91
date: 2026-12-11
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" compress
measure: 6 cases of 1 twin directories, worst Xo / Go 1.001 over the cases above 5 ms (Proven at or under 1.05), 1m42s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/compress, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/compress/none | 7.4 | 4.3 | 0.581 |
| bench/perf/compress/gzip | 628.5 | 628.0 | 1.001 |
| bench/perf/compress/gzip1 | 140.4 | 53.9 | 0.385 |
| bench/perf/compress/gunzip | 112.8 | 100.7 | 0.890 |
| bench/perf/compress/deflate | 629.6 | 629.9 | 0.997 |
| bench/perf/compress/inflate | 111.8 | 94.3 | 0.843 |
