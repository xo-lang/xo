kind: perf
module: jsonrpc
result: pass
commit: 31f6ed7cd
source: c166b5746fc47f33fa4f381dbebbdad4eaffadfcb562d66ee0476fc0ea75690b
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" jsonrpc
measure: 3 cases of 1 twin directories, worst Xo / Go 0.340 over the cases above 5 ms (Proven at or under 1.05), 43s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jsonrpc, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jsonrpc/none (under 5 ms: startup) | 1.7 | 1.2 | 0.725 |
| bench/perf/jsonrpc/encode | 80.8 | 27.4 | 0.340 |
| bench/perf/jsonrpc/decode | 1065.4 | 56.5 | 0.053 |
