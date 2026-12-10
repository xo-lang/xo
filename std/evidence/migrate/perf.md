kind: perf
module: migrate
result: pass
commit: 31f6ed7cd
source: acd2f00e78b26a223e18084e7385e21393a7e15216de3f69bfe83e7b67d4ceab
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" migrate
measure: 2 cases of 1 twin directories, worst Xo / Go 0.605 over the cases above 5 ms (Proven at or under 1.05), 20s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/migrate, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/migrate/none (under 5 ms: startup) | 1.4 | 1.1 | 0.783 |
| bench/perf/migrate/parse | 310.0 | 186.0 | 0.605 |
