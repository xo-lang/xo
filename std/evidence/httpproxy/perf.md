kind: perf
module: httpproxy
result: pass
commit: 00c2679fe
source: 07355102c2e6146b32467d6ba0dbc13e5a53d0d24e817b4a2ce67e13224897c6
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" httpproxy
measure: 3 cases of 1 twin directories, worst Xo / Go 0.740 over the cases above 5 ms (Proven at or under 1.05), 52s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/httpproxy_rules, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/httpproxy_rules/none (under 5 ms: startup) | 2.0 | 1.3 | 0.638 |
| bench/perf/httpproxy_rules/route | 314.5 | 166.1 | 0.527 |
| bench/perf/httpproxy_rules/rules | 581.0 | 429.9 | 0.740 |
