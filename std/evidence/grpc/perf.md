kind: perf
module: grpc
result: pass
commit: 02975987d
source: b214a79d5cb925c398f5abe2bb56bf04c712fb8d0b05cc3fc6226e0f5fd1603b
date: 2026-12-11
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" grpc
measure: 3 cases of 1 twin directories, worst Xo / Go 0.988 over the cases above 5 ms (Proven at or under 1.05), 4m6s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/grpc, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/grpc/none | 6.0 | 2.6 | 0.424 |
| bench/perf/grpc/unary | 3800.7 | 3745.4 | 0.988 |
| bench/perf/grpc/stream | 57.1 | 41.8 | 0.734 |
