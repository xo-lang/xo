kind: perf
module: cookiejar
result: pass
commit: 31f6ed7cd
source: 6a5f029cf5ecb3d343037828035e91ee2d154dc6329cdad609d60383503ecdd5
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" cookiejar
measure: 4 cases of 1 twin directories, worst Xo / Go 0.915 over the cases above 5 ms (Proven at or under 1.05), 34s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/cookiejar, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/cookiejar/none (under 5 ms: startup) | 2.2 | 1.2 | 0.560 |
| bench/perf/cookiejar/set | 82.9 | 58.6 | 0.708 |
| bench/perf/cookiejar/get | 150.7 | 135.8 | 0.902 |
| bench/perf/cookiejar/both | 254.2 | 232.7 | 0.915 |
