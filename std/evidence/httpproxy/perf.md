kind: perf
module: httpproxy
result: pass
commit: f7ee6fc14
source: 5c9504dd721cb64ceb53fe1533b8279f095c687e3b484b854b6e2f6990edcb20
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
replaces: a row from darwin/arm64 (darwin/arm64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" httpproxy
measure: 3 cases of 1 twin directories, worst Xo / Go 0.686 over the cases above 5 ms (Proven at or under 1.05), 53s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/httpproxy_rules, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/httpproxy_rules/none (under 5 ms: startup) | 2.1 | 1.2 | 0.548 |
| bench/perf/httpproxy_rules/route | 323.5 | 152.5 | 0.471 |
| bench/perf/httpproxy_rules/rules | 620.1 | 425.1 | 0.686 |
