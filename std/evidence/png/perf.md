kind: perf
module: png
result: pass
commit: 31f6ed7cd
source: 109f1e7d69c54bf76097fb6d406bd1bf71a85a96b16a0c87fa8ddf353cd0274c
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" png
measure: 3 cases of 1 twin directories, worst Xo / Go 1.029 over the cases above 5 ms (Proven at or under 1.05), 33s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/png, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/png/encode | 365.9 | 372.1 | 1.017 |
| bench/perf/png/decode | 68.1 | 70.0 | 1.029 |
| bench/perf/png/none | 44.5 | 44.8 | 1.010 |
