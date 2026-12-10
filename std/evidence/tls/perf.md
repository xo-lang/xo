kind: perf
module: tls
result: pass
commit: 31f6ed7cd
source: f064ec76851260a440bd084ac7bb67410f780ea82bade2603eb2ea871204d9cc
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" tls
measure: 2 cases of 1 twin directories, worst Xo / Go 0.697 over the cases above 5 ms (Proven at or under 1.05), 12m51s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/tlsloop, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/tlsloop/small | 5427.3 | 3780.1 | 0.697 |
| bench/perf/tlsloop/big | 9516.8 | 5976.7 | 0.628 |
