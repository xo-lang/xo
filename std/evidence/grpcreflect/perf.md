kind: perf
module: grpcreflect
result: pass
commit: 31f6ed7cd
source: 1ee5423542d4c7526e9c3b737c9ae8adbdd262b310e72a8cce5c3b7a61889777
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" grpcreflect
measure: 3 cases of 1 twin directories, worst Xo / Go 0.923 over the cases above 5 ms (Proven at or under 1.05), 5m11s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/grpcreflect, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/grpcreflect/none | 7.1 | 3.5 | 0.494 |
| bench/perf/grpcreflect/stream | 4658.9 | 4293.7 | 0.923 |
| bench/perf/grpcreflect/files | 424.3 | 361.7 | 0.855 |
