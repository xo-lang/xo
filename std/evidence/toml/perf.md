kind: perf
module: toml
result: pass
commit: fdb420a8f
source: acdf62392369a7258ae8cf741942618ff046ede3af1096f6427ded5ac59e9a2a
date: 2026-12-14
host: linux/amd64
arch: darwin/arm64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" toml
measure: 3 cases of 1 twin directories, worst Xo / Go 0.894 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/toml, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/toml/none (under 5 ms: startup) | 3.3 | 2.8 | 0.856 |
| bench/perf/toml/decode | 47.0 | 42.1 | 0.894 |
| bench/perf/toml/encode | 33.8 | 16.5 | 0.486 |
