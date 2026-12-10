kind: perf
module: testing
result: pass
commit: 31f6ed7cd
source: e0f3fe420aa7b020cbbd114a0e7e53c450eb9f6bd9a4be2e60cae8e11e0f83c4
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" testing
measure: 1 cases of 1 twin directories, worst Xo / Go 0.295 over the cases above 5 ms (Proven at or under 1.05), 12s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/testing, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/testing | 181.1 | 53.2 | 0.295 |
