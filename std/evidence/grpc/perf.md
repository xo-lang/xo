kind: perf
module: grpc
result: pass
commit: 31f6ed7cd
source: 154eaa0e717c8481c53088e6c7e569bfeb7641c9124b763cdea90ce0641d6e4d
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" grpc
measure: 3 cases of 1 twin directories, worst Xo / Go 0.981 over the cases above 5 ms (Proven at or under 1.05), 4m36s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/grpc, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/grpc/none | 6.5 | 2.8 | 0.433 |
| bench/perf/grpc/unary | 4263.1 | 4176.6 | 0.981 |
| bench/perf/grpc/stream | 57.4 | 42.4 | 0.743 |
