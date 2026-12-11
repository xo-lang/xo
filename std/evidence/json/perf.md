kind: perf
module: json
result: pass
commit: 595c746f0
source: 19c7880f43f778cab33f24802772695b9c459a8658573cc77c3b165f9d7946c0
date: 2026-12-11
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" json
measure: 25 cases of 8 twin directories, worst Xo / Go 1.039 over the cases above 5 ms (Proven at or under 1.05), 8m56s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jsonf32, bench/perf/jsonindent, bench/perf/jsonmap, bench/perf/jsonown, bench/perf/jsontag, bench/perf/jsontoken, bench/perf/jsontwin, bench/perf/jsonvalue, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jsonf32/none (under 5 ms: startup) | 1.4 | 1.1 | 0.803 |
| bench/perf/jsonf32/encode | 43.0 | 29.9 | 0.697 |
| bench/perf/jsonindent/none (under 5 ms: startup) | 1.5 | 1.1 | 0.772 |
| bench/perf/jsonindent/indent | 145.3 | 89.5 | 0.616 |
| bench/perf/jsonindent/rawfield | 207.1 | 125.7 | 0.609 |
| bench/perf/jsonmap/small | 25.5 | 11.5 | 0.460 |
| bench/perf/jsonmap/large | 71.5 | 38.9 | 0.545 |
| bench/perf/jsonmap/none (under 5 ms: startup) | 1.5 | 1.2 | 0.803 |
| bench/perf/jsonown/none | 17.1 | 5.5 | 0.314 |
| bench/perf/jsonown/strfield | 868.4 | 455.9 | 0.510 |
| bench/perf/jsonown/via | 1535.1 | 367.0 | 0.234 |
| bench/perf/jsonown/value | 1284.9 | 545.0 | 0.419 |
| bench/perf/jsontag/none (under 5 ms: startup) | 2.3 | 1.4 | 0.616 |
| bench/perf/jsontag/external | 2206.5 | 164.0 | 0.074 |
| bench/perf/jsontag/tagfirst | 1776.3 | 156.4 | 0.088 |
| bench/perf/jsontag/taglast | 1775.5 | 157.6 | 0.089 |
| bench/perf/jsontag/onepass | 1019.4 | 156.0 | 0.153 |
| bench/perf/jsontoken/none (under 5 ms: startup) | 1.5 | 1.1 | 0.756 |
| bench/perf/jsontoken/read | 998.1 | 170.9 | 0.171 |
| bench/perf/jsontoken/write | 73.1 | 75.0 | 1.039 |
| bench/perf/jsontwin/decode | 110.8 | 24.9 | 0.225 |
| bench/perf/jsontwin/encode | 29.2 | 14.5 | 0.494 |
| bench/perf/jsonvalue/none (under 5 ms: startup) | 2.2 | 1.3 | 0.592 |
| bench/perf/jsonvalue/to | 557.7 | 25.9 | 0.046 |
| bench/perf/jsonvalue/from | 778.9 | 134.7 | 0.173 |
