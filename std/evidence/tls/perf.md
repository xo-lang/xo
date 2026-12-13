kind: perf
module: tls
result: pass
commit: f37e2ac16
source: 3ac592cf9223158c4deb8e4d09802ffcb65ac294218ee5a5da4a4a956f4d751c
date: 2026-12-13
host: darwin/arm64
arch: darwin/arm64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" tls
measure: 2 cases of 1 twin directories, worst Xo / Go 0.721 over the cases above 5 ms (Proven at or under 1.05), 4m18s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/tlsloop, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/tlsloop/small | 1526.4 | 1089.6 | 0.721 |
| bench/perf/tlsloop/big | 4020.3 | 1714.3 | 0.440 |
