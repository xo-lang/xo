kind: perf
module: protoparse
result: pass
commit: 31f6ed7cd
source: 7958aaa5b0ca2b2bac92c28bad9d584f40c810594ad6bba24e95673d7aa013b2
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" protoparse
measure: 2 cases of 1 twin directories, worst Xo / Go 0.396 over the cases above 5 ms (Proven at or under 1.05), 42s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/protoparse, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/protoparse/none (under 5 ms: startup) | 2.2 | 1.4 | 0.613 |
| bench/perf/protoparse/parse | 817.2 | 324.5 | 0.396 |
