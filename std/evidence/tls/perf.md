kind: perf
module: tls
result: pass
commit: f414b4281
source: 5ed3628d6cdfbafeb95be0e196ff2904ec07d3bfad101421779f07c999b7fbea
date: 2026-12-13
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" tls
measure: 2 cases of 1 twin directories, worst Xo / Go 0.832 over the cases above 5 ms (Proven at or under 1.05), 12m16s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/tlsloop, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/tlsloop/small | 4903.4 | 4090.7 | 0.832 |
| bench/perf/tlsloop/big | 8579.2 | 5952.9 | 0.695 |
