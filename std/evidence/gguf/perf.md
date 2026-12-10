kind: perf
module: gguf
result: pass
commit: 31f6ed7cd
source: 093807e1187b6f004c80ff2a8164305a3710f106c4293d90591c68d3011ef4b1
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" gguf
measure: 3 cases of 1 twin directories, worst Xo / Go 0.565 over the cases above 5 ms (Proven at or under 1.05), 20s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/gguf, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/gguf/none | 49.3 | 26.5 | 0.544 |
| bench/perf/gguf/load | 291.1 | 63.8 | 0.220 |
| bench/perf/gguf/scan | 54.8 | 30.1 | 0.565 |
