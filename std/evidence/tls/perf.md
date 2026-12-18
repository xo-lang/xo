kind: perf
module: tls
result: pass
commit: e40845618
source: 455bfbdd869575326a43e7538e2b38081d325f703c59987ec52482deed34b3db
date: 2026-12-18
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" tls
measure: 2 cases of 1 twin directories, worst Xo / Go 0.849 over the cases above 5 ms (Proven at or under 1.05), 13m52s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/tlsloop, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/tlsloop/small | 5407.0 | 4583.7 | 0.849 |
| bench/perf/tlsloop/big | 9986.2 | 6713.7 | 0.672 |
