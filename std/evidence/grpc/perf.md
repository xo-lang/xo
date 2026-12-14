kind: perf
module: grpc
result: pass
commit: 90ac583a5
source: 29d13e807b8bab42eab6625dad6b19344b18bf9c4097fadcf4acf31c34efeb4c
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" grpc
measure: 3 cases of 1 twin directories, worst Xo / Go 0.975 over the cases above 5 ms (Proven at or under 1.05), 4m36s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/grpc, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/grpc/none | 6.5 | 2.6 | 0.401 |
| bench/perf/grpc/unary | 4277.9 | 4176.5 | 0.975 |
| bench/perf/grpc/stream | 57.1 | 42.1 | 0.741 |
