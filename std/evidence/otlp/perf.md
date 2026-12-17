kind: perf
module: otlp
result: pass
commit: 391c8c3f4
source: aba89484d78a5f458fefd2e5dae96c9c4c72776dd49542f0c94c4a07617f9d34
date: 2026-12-11
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" otlp
measure: 3 cases of 1 twin directories, worst Xo / Go 0.382 over the cases above 5 ms (Proven at or under 1.05), 1m4s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/otlp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/otlp/none (under 5 ms: startup) | 2.8 | 1.3 | 0.456 |
| bench/perf/otlp/traces | 1073.3 | 243.4 | 0.227 |
| bench/perf/otlp/metrics | 403.3 | 154.5 | 0.382 |
