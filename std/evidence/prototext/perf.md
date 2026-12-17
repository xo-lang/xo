kind: perf
module: prototext
result: pass
commit: 31f6ed7cd
source: 2f655bc379705a9fa2b85200442407dce01971b863639965c4218f1e42c9dc5d
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" prototext
measure: 3 cases of 1 twin directories, worst Xo / Go 0.979 over the cases above 5 ms (Proven at or under 1.05), 13s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/prototext, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/prototext/none (under 5 ms: startup) | 1.8 | 1.2 | 0.677 |
| bench/perf/prototext/marshal | 57.1 | 51.7 | 0.913 |
| bench/perf/prototext/format | 56.5 | 55.1 | 0.979 |
