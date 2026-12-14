kind: perf
module: textproto
result: pass
commit: 288ea74ce0
source: df8ad53b5e67bd88980ee895eae7211991049fdc505d7d28ed5b3383ed56ab0c
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" textproto
measure: 4 cases of 1 twin directories, worst Xo / Go 0.738 over the cases above 5 ms (Proven at or under 1.05), 32s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/textproto, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/textproto/none (under 5 ms: startup) | 2.0 | 1.1 | 0.536 |
| bench/perf/textproto/header | 249.9 | 152.2 | 0.615 |
| bench/perf/textproto/canonical | 90.9 | 66.8 | 0.738 |
| bench/perf/textproto/dot | 241.4 | 87.9 | 0.368 |
