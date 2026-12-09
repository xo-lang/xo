kind: perf
module: json
result: pass
commit: 4e8a57166
source: 702d410806e574e7bea32e24e0a44231f9e23d993d7f9f0808c7014fab329254
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" json
measure: 25 cases of 8 twin directories, worst Xo / Go 0.968 over the cases above 5 ms (Proven at or under 1.05), 8m26s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jsonf32, bench/perf/jsonindent, bench/perf/jsonmap, bench/perf/jsonown, bench/perf/jsontag, bench/perf/jsontoken, bench/perf/jsontwin, bench/perf/jsonvalue, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jsonf32/none (under 5 ms: startup) | 1.5 | 1.2 | 0.803 |
| bench/perf/jsonf32/encode | 42.5 | 31.6 | 0.744 |
| bench/perf/jsonindent/none (under 5 ms: startup) | 1.6 | 1.2 | 0.771 |
| bench/perf/jsonindent/indent | 148.3 | 92.4 | 0.624 |
| bench/perf/jsonindent/rawfield | 204.5 | 142.0 | 0.690 |
| bench/perf/jsonmap/small | 25.7 | 12.7 | 0.481 |
| bench/perf/jsonmap/large | 73.4 | 37.9 | 0.519 |
| bench/perf/jsonmap/none (under 5 ms: startup) | 1.6 | 1.3 | 0.799 |
| bench/perf/jsonown/none | 17.4 | 5.6 | 0.324 |
| bench/perf/jsonown/strfield | 827.6 | 372.9 | 0.450 |
| bench/perf/jsonown/via | 1278.1 | 307.5 | 0.240 |
| bench/perf/jsonown/value | 1139.3 | 364.4 | 0.321 |
| bench/perf/jsontag/none (under 5 ms: startup) | 2.1 | 1.3 | 0.623 |
| bench/perf/jsontag/external | 2183.3 | 163.0 | 0.075 |
| bench/perf/jsontag/tagfirst | 1779.5 | 159.4 | 0.090 |
| bench/perf/jsontag/taglast | 1774.5 | 161.9 | 0.091 |
| bench/perf/jsontag/onepass | 1019.8 | 159.3 | 0.156 |
| bench/perf/jsontoken/none (under 5 ms: startup) | 1.7 | 1.3 | 0.760 |
| bench/perf/jsontoken/read | 995.0 | 193.9 | 0.195 |
| bench/perf/jsontoken/write | 72.6 | 69.8 | 0.968 |
| bench/perf/jsontwin/decode | 110.7 | 24.8 | 0.224 |
| bench/perf/jsontwin/encode | 29.0 | 14.9 | 0.513 |
| bench/perf/jsonvalue/none (under 5 ms: startup) | 2.2 | 1.4 | 0.604 |
| bench/perf/jsonvalue/to | 548.0 | 25.4 | 0.046 |
| bench/perf/jsonvalue/from | 778.3 | 136.8 | 0.176 |
