kind: perf
module: xmlcodec
result: pass
commit: b3972198f
source: c0e5f49d8e459b55f8a73b6dd97b64ecf4ac15482efa15641e64ced0457dcb0f
date: 2026-12-09
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" xmlcodec
measure: 3 cases of 1 twin directories, worst Xo / Go 0.536 over the cases above 5 ms (Proven at or under 1.05), 51s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/xmlcodec, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/xmlcodec/none (under 5 ms: startup) | 1.6 | 1.2 | 0.758 |
| bench/perf/xmlcodec/encode | 230.6 | 78.5 | 0.341 |
| bench/perf/xmlcodec/decode | 760.0 | 407.6 | 0.536 |
