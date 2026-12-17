kind: perf
module: htmlparse
result: pass
commit: 31f6ed7cd
source: 73ea3215f34e049f1cc26719336c27cdf243aeeca7c053c98aa619a31e7f1a65
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" htmlparse
measure: 5 cases of 1 twin directories, worst Xo / Go 0.895 over the cases above 5 ms (Proven at or under 1.05), 53s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/htmlparse, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/htmlparse/none (under 5 ms: startup) | 1.7 | 1.2 | 0.730 |
| bench/perf/htmlparse/parse | 296.7 | 252.4 | 0.852 |
| bench/perf/htmlparse/tok | 152.5 | 77.2 | 0.506 |
| bench/perf/htmlparse/ent | 341.8 | 306.6 | 0.895 |
| bench/perf/htmlparse/render | 58.4 | 46.9 | 0.804 |
