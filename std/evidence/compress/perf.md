kind: perf
module: compress
result: pass
commit: 28cc37dd4
source: 27ff7c58afdefec5fd7c26661c49891a27aa93fb30ed822fdeb33dc6b0e17b91
date: 2026-12-14
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" compress
measure: 6 cases of 1 twin directories, worst Xo / Go 0.821 over the cases above 5 ms (Proven at or under 1.05), 1m37s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/compress, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/compress/none | 7.8 | 4.1 | 0.532 |
| bench/perf/compress/gzip | 639.2 | 524.9 | 0.821 |
| bench/perf/compress/gzip1 | 156.8 | 53.3 | 0.342 |
| bench/perf/compress/gunzip | 118.9 | 89.3 | 0.753 |
| bench/perf/compress/deflate | 639.3 | 523.4 | 0.821 |
| bench/perf/compress/inflate | 117.6 | 83.6 | 0.718 |
