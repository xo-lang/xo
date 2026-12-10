kind: perf
module: otlp
result: pass
commit: 31f6ed7cd
source: 84a83b5055bc24e58a76b4bac1571dafa4ba3acf5e54f56ab5a8e1828d42a44d
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" otlp
measure: 3 cases of 1 twin directories, worst Xo / Go 0.422 over the cases above 5 ms (Proven at or under 1.05), 1m8s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/otlp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/otlp/none (under 5 ms: startup) | 2.9 | 1.3 | 0.458 |
| bench/perf/otlp/traces | 1060.7 | 269.0 | 0.254 |
| bench/perf/otlp/metrics | 391.7 | 164.8 | 0.422 |
