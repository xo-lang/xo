kind: perf
module: xml
result: pass
commit: 429b479da
source: 6025eee47bd2a078620532f57d55f7e872e8305190b41960d1ff3b39d3f962a3
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" xml
measure: 5 cases of 1 twin directories, worst Xo / Go 0.749 over the cases above 5 ms (Proven at or under 1.05), 55s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/xml, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/xml/none | 5.2 | 2.8 | 0.535 |
| bench/perf/xml/tokens | 230.6 | 145.7 | 0.631 |
| bench/perf/xml/stream | 230.0 | 117.3 | 0.511 |
| bench/perf/xml/source | 231.6 | 173.6 | 0.749 |
| bench/perf/xml/tree | 331.1 | 157.0 | 0.476 |
