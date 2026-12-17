kind: perf
module: json
result: pass
commit: 28cc37dd4
source: 19c7880f43f778cab33f24802772695b9c459a8658573cc77c3b165f9d7946c0
date: 2026-12-15
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" json
measure: 25 cases of 8 twin directories, worst Xo / Go 0.958 over the cases above 5 ms (Proven at or under 1.05), 8m36s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jsonf32, bench/perf/jsonindent, bench/perf/jsonmap, bench/perf/jsonown, bench/perf/jsontag, bench/perf/jsontoken, bench/perf/jsontwin, bench/perf/jsonvalue, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jsonf32/none (under 5 ms: startup) | 1.6 | 1.1 | 0.671 |
| bench/perf/jsonf32/encode | 43.4 | 29.3 | 0.678 |
| bench/perf/jsonindent/none (under 5 ms: startup) | 1.7 | 1.1 | 0.645 |
| bench/perf/jsonindent/indent | 152.8 | 90.0 | 0.590 |
| bench/perf/jsonindent/rawfield | 213.9 | 121.3 | 0.567 |
| bench/perf/jsonmap/small | 26.7 | 10.8 | 0.399 |
| bench/perf/jsonmap/large | 73.6 | 37.8 | 0.515 |
| bench/perf/jsonmap/none (under 5 ms: startup) | 1.7 | 1.2 | 0.691 |
| bench/perf/jsonown/none | 20.4 | 5.7 | 0.270 |
| bench/perf/jsonown/strfield | 829.1 | 354.3 | 0.425 |
| bench/perf/jsonown/via | 1287.4 | 304.8 | 0.237 |
| bench/perf/jsonown/value | 1110.2 | 350.9 | 0.316 |
| bench/perf/jsontag/none (under 5 ms: startup) | 2.3 | 1.2 | 0.527 |
| bench/perf/jsontag/external | 2280.7 | 169.1 | 0.074 |
| bench/perf/jsontag/tagfirst | 1819.7 | 154.4 | 0.085 |
| bench/perf/jsontag/taglast | 1817.8 | 154.6 | 0.085 |
| bench/perf/jsontag/onepass | 1061.1 | 154.3 | 0.145 |
| bench/perf/jsontoken/none (under 5 ms: startup) | 1.8 | 1.1 | 0.647 |
| bench/perf/jsontoken/read | 1069.1 | 171.5 | 0.161 |
| bench/perf/jsontoken/write | 75.2 | 71.7 | 0.958 |
| bench/perf/jsontwin/decode | 112.5 | 24.3 | 0.216 |
| bench/perf/jsontwin/encode | 31.3 | 13.7 | 0.434 |
| bench/perf/jsonvalue/none (under 5 ms: startup) | 2.4 | 1.3 | 0.518 |
| bench/perf/jsonvalue/to | 580.8 | 25.5 | 0.044 |
| bench/perf/jsonvalue/from | 811.1 | 133.9 | 0.165 |
