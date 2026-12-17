kind: perf
module: tls
result: pass
commit: bd45cebe9
source: 1d733af04c87c8cf1475a08396eb0bfc7e30515888cffad62bdee89a02793983
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
replaces: a row from darwin/arm64 (darwin/arm64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" tls
measure: 2 cases of 1 twin directories, worst Xo / Go 0.860 over the cases above 5 ms (Proven at or under 1.05), 13m54s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/tlsloop, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/tlsloop/small | 5401.6 | 4650.5 | 0.860 |
| bench/perf/tlsloop/big | 9965.1 | 6740.0 | 0.676 |
