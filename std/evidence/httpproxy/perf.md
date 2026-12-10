kind: perf
module: httpproxy
result: fail
commit: 31f6ed7cd
source: d5d5c5c0d9b21a3381e269c5fc4843676724c4b196864b411d965709c6976d07
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" httpproxy
measure: 3 cases of 1 twin directories, worst Xo / Go 1.427 over the cases above 5 ms (Proven at or under 1.05), 1m3s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/httpproxy_rules, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/httpproxy_rules/none (under 5 ms: startup) | 2.0 | 1.3 | 0.650 |
| bench/perf/httpproxy_rules/route | 314.8 | 448.8 | 1.427 |
| bench/perf/httpproxy_rules/rules | 586.9 | 496.2 | 0.845 |
