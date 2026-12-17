kind: perf
module: asn1
result: pass
commit: 31f6ed7cd
source: 4489fabd3f2ddf83a4b2eab40030bb88675b03f9c1286c02398ae75c0f86b484
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" asn1
measure: 3 cases of 1 twin directories, worst Xo / Go 0.342 over the cases above 5 ms (Proven at or under 1.05), 40s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/asn1, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/asn1/none (under 5 ms: startup) | 1.6 | 1.3 | 0.821 |
| bench/perf/asn1/parse | 378.0 | 129.2 | 0.342 |
| bench/perf/asn1/der | 501.6 | 121.0 | 0.242 |
