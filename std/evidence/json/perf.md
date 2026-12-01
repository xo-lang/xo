kind: perf
module: json
result: pass
commit: 429b479da
source: 0eebadbf7e521ddadc373a6cecf4cb8f68a2c89145161ce24e6250474bc8f1c6
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" json
measure: 25 cases of 8 twin directories, worst Xo / Go 1.032 over the cases above 5 ms (Proven at or under 1.05), 8m29s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jsonf32, bench/perf/jsonindent, bench/perf/jsonmap, bench/perf/jsonown, bench/perf/jsontag, bench/perf/jsontoken, bench/perf/jsontwin, bench/perf/jsonvalue, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jsonf32/none (under 5 ms: startup) | 1.5 | 1.2 | 0.800 |
| bench/perf/jsonf32/encode | 42.8 | 30.1 | 0.701 |
| bench/perf/jsonindent/none (under 5 ms: startup) | 1.6 | 1.2 | 0.755 |
| bench/perf/jsonindent/indent | 146.0 | 93.8 | 0.643 |
| bench/perf/jsonindent/rawfield | 203.8 | 123.8 | 0.608 |
| bench/perf/jsonmap/small | 25.6 | 11.4 | 0.444 |
| bench/perf/jsonmap/large | 72.3 | 41.4 | 0.574 |
| bench/perf/jsonmap/none (under 5 ms: startup) | 1.6 | 1.3 | 0.808 |
| bench/perf/jsonown/none | 16.9 | 6.1 | 0.363 |
| bench/perf/jsonown/strfield | 873.7 | 377.0 | 0.434 |
| bench/perf/jsonown/via | 1329.4 | 306.4 | 0.230 |
| bench/perf/jsonown/value | 1182.8 | 339.9 | 0.287 |
| bench/perf/jsontag/none (under 5 ms: startup) | 2.1 | 1.3 | 0.616 |
| bench/perf/jsontag/external | 2183.1 | 164.5 | 0.075 |
| bench/perf/jsontag/tagfirst | 1781.0 | 154.7 | 0.087 |
| bench/perf/jsontag/taglast | 1777.4 | 156.1 | 0.088 |
| bench/perf/jsontag/onepass | 1024.4 | 155.0 | 0.152 |
| bench/perf/jsontoken/none (under 5 ms: startup) | 1.6 | 1.3 | 0.773 |
| bench/perf/jsontoken/read | 1034.1 | 189.7 | 0.183 |
| bench/perf/jsontoken/write | 72.4 | 74.5 | 1.032 |
| bench/perf/jsontwin/decode | 110.1 | 24.8 | 0.226 |
| bench/perf/jsontwin/encode | 29.1 | 14.5 | 0.490 |
| bench/perf/jsonvalue/none (under 5 ms: startup) | 2.2 | 1.3 | 0.608 |
| bench/perf/jsonvalue/to | 547.7 | 25.8 | 0.047 |
| bench/perf/jsonvalue/from | 782.5 | 134.4 | 0.172 |
