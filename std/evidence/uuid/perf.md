kind: perf
module: uuid
result: pass
commit: 31f6ed7cd
source: 70653b9b5ddb2e468e09d79a16378f89951c6e30cd1731dde359eb95c61a0999
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" uuid
measure: 5 cases of 1 twin directories, worst Xo / Go 0.935 over the cases above 5 ms (Proven at or under 1.05), 10s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/uuid, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/uuid/none (under 5 ms: startup) | 2.3 | 1.5 | 0.666 |
| bench/perf/uuid/parse | 17.1 | 16.5 | 0.935 |
| bench/perf/uuid/string | 13.0 | 10.1 | 0.748 |
| bench/perf/uuid/bytes (under 5 ms: startup) | 2.8 | 3.7 | 1.309 |
| bench/perf/uuid/v4 | 28.4 | 5.6 | 0.196 |
