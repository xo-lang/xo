kind: perf
module: log
result: pass
commit: 578964898
source: 713d7f7a7999e909225cbf929ecb3c4358a1717e9128c8c1f9edb95ff73678ca
date: 2026-12-11
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" log
measure: 4 cases of 1 twin directories, worst Xo / Go 0.976 over the cases above 5 ms (Proven at or under 1.05), 27s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/log, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/log/none (under 5 ms: startup) | 1.5 | 1.6 | 1.032 |
| bench/perf/log/filtered | 8.6 | 1.4 | 0.160 |
| bench/perf/log/text | 130.8 | 121.4 | 0.928 |
| bench/perf/log/json | 122.0 | 118.9 | 0.976 |
