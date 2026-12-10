kind: perf
module: cli
result: pass
commit: 31f6ed7cd
source: 05fed9662f151be0914cfdf03ec47e65135f4b38ee4a26aeb0bca4b2429290ab
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" cli
measure: 2 cases of 1 twin directories, worst Xo / Go 0.788 over the cases above 5 ms (Proven at or under 1.05), 14s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/cli, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/cli/none (under 5 ms: startup) | 1.5 | 1.2 | 0.808 |
| bench/perf/cli/parse | 161.4 | 127.1 | 0.788 |
