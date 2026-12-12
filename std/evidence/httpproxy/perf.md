kind: perf
module: httpproxy
result: pass
commit: 0b772d824
source: 4a2b6438395c345d70b89079bca14f0d8a8f68e2bb0e0b959877188f4b9afd6d
date: 2026-12-12
host: darwin/arm64
arch: darwin/arm64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" httpproxy
measure: 3 cases of 1 twin directories, worst Xo / Go 0.638 over the cases above 5 ms (Proven at or under 1.05), 41s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/httpproxy_rules, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/httpproxy_rules/none (under 5 ms: startup) | 3.4 | 3.0 | 0.877 |
| bench/perf/httpproxy_rules/route | 286.6 | 145.0 | 0.512 |
| bench/perf/httpproxy_rules/rules | 466.9 | 296.8 | 0.638 |
