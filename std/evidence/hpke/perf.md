kind: perf
module: hpke
result: pass
commit: 31f6ed7cd
source: 00fd38f67d6760aa2d4b699ba7810310a066f6cce5d9f622b072507cefd262da
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" hpke
measure: 3 cases of 1 twin directories, worst Xo / Go 0.909 over the cases above 5 ms (Proven at or under 1.05), 1m1s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/hpke, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/hpke/none (under 5 ms: startup) | 1.6 | 1.3 | 0.818 |
| bench/perf/hpke/setup | 872.7 | 792.9 | 0.909 |
| bench/perf/hpke/stream | 85.5 | 50.8 | 0.595 |
