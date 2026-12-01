kind: perf
module: compress
result: pass
commit: 92882535c
source: 1344062f50b32b2eee230c356bcee0b7c9494c0ea3fe4b89f58bd691f63d89ba
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" compress
measure: 6 cases of 1 twin directories, worst Xo / Go 0.943 over the cases above 5 ms (Proven at or under 1.05), 1m39s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/compress, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/compress/none | 7.5 | 4.3 | 0.576 |
| bench/perf/compress/gzip | 632.6 | 595.3 | 0.942 |
| bench/perf/compress/gzip1 | 138.5 | 60.1 | 0.434 |
| bench/perf/compress/gunzip | 113.0 | 96.8 | 0.853 |
| bench/perf/compress/deflate | 630.2 | 594.0 | 0.943 |
| bench/perf/compress/inflate | 112.5 | 91.5 | 0.813 |
