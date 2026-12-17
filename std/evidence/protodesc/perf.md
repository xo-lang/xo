kind: perf
module: protodesc
result: pass
commit: 68f3361fc
source: 50206df4f765a243e7c6ad3a1624d823e956c49351927c1373633a6a4d423bb5
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" protodesc
measure: 3 cases of 1 twin directories, worst Xo / Go 0.775 over the cases above 5 ms (Proven at or under 1.05), 17s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/protodesc, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/protodesc/none (under 5 ms: startup) | 2.0 | 1.1 | 0.567 |
| bench/perf/protodesc/decode | 160.6 | 86.1 | 0.538 |
| bench/perf/protodesc/encode | 57.5 | 44.5 | 0.775 |
