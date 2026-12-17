kind: perf
module: multipart
result: pass
commit: 40d83212f
source: 099833758c73c6d68515a9697486e40526f98352c0a51bd6b3db88401d08ad9d
date: 2026-12-09
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" multipart
measure: 3 cases of 1 twin directories, worst Xo / Go 0.409 over the cases above 5 ms (Proven at or under 1.05), 26s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/multipart, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/multipart/none (under 5 ms: startup) | 2.2 | 1.3 | 0.592 |
| bench/perf/multipart/parse | 316.1 | 129.7 | 0.409 |
| bench/perf/multipart/write | 190.3 | 52.1 | 0.274 |
