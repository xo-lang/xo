kind: perf
module: tls
result: pass
commit: 15b4d979c
source: fbb36b62f814cfc9363d78d165bee6771ade2b1bb15ab0214521361c4230e719
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" tls
measure: 2 cases of 1 twin directories, worst Xo / Go 0.784 over the cases above 5 ms (Proven at or under 1.05), 12m1s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/tlsloop, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/tlsloop/small | 4902.4 | 3842.3 | 0.784 |
| bench/perf/tlsloop/big | 8629.1 | 5680.6 | 0.659 |
