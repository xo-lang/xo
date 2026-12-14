kind: perf
module: json
result: pass
commit: e70a24785
source: 19c7880f43f778cab33f24802772695b9c459a8658573cc77c3b165f9d7946c0
date: 2026-12-14
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" json
measure: 25 cases of 8 twin directories, worst Xo / Go 1.009 over the cases above 5 ms (Proven at or under 1.05), 8m32s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jsonf32, bench/perf/jsonindent, bench/perf/jsonmap, bench/perf/jsonown, bench/perf/jsontag, bench/perf/jsontoken, bench/perf/jsontwin, bench/perf/jsonvalue, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jsonf32/none (under 5 ms: startup) | 1.5 | 1.1 | 0.712 |
| bench/perf/jsonf32/encode | 42.6 | 29.4 | 0.690 |
| bench/perf/jsonindent/none (under 5 ms: startup) | 1.6 | 1.1 | 0.683 |
| bench/perf/jsonindent/indent | 146.3 | 88.1 | 0.604 |
| bench/perf/jsonindent/rawfield | 206.2 | 121.3 | 0.588 |
| bench/perf/jsonmap/small | 25.5 | 10.2 | 0.392 |
| bench/perf/jsonmap/large | 72.8 | 38.2 | 0.528 |
| bench/perf/jsonmap/none (under 5 ms: startup) | 1.6 | 1.2 | 0.726 |
| bench/perf/jsonown/none | 17.0 | 5.4 | 0.320 |
| bench/perf/jsonown/strfield | 853.4 | 350.3 | 0.409 |
| bench/perf/jsonown/via | 1303.1 | 310.5 | 0.237 |
| bench/perf/jsonown/value | 1164.8 | 378.8 | 0.324 |
| bench/perf/jsontag/none (under 5 ms: startup) | 2.1 | 1.2 | 0.558 |
| bench/perf/jsontag/external | 2190.8 | 165.4 | 0.076 |
| bench/perf/jsontag/tagfirst | 1786.7 | 158.8 | 0.089 |
| bench/perf/jsontag/taglast | 1779.9 | 158.1 | 0.089 |
| bench/perf/jsontag/onepass | 1027.1 | 158.5 | 0.154 |
| bench/perf/jsontoken/none (under 5 ms: startup) | 1.6 | 1.1 | 0.684 |
| bench/perf/jsontoken/read | 1100.8 | 174.5 | 0.158 |
| bench/perf/jsontoken/write | 72.5 | 72.7 | 1.009 |
| bench/perf/jsontwin/decode | 110.1 | 25.6 | 0.232 |
| bench/perf/jsontwin/encode | 29.0 | 14.1 | 0.490 |
| bench/perf/jsonvalue/none (under 5 ms: startup) | 2.2 | 1.2 | 0.548 |
| bench/perf/jsonvalue/to | 551.9 | 26.3 | 0.048 |
| bench/perf/jsonvalue/from | 799.8 | 137.9 | 0.172 |
