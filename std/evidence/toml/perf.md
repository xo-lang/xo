kind: perf
module: toml
result: pass
commit: ef0b054fc
source: cb3dc15feff8f5ff6dd3e9d426b710258d9a7baeb2c88cddabe522b19398105e
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/amd64 (darwin/arm64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" toml
measure: 3 cases of 1 twin directories, worst Xo / Go 0.778 over the cases above 5 ms (Proven at or under 1.05), 11s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/toml, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/toml/none (under 5 ms: startup) | 1.7 | 1.1 | 0.653 |
| bench/perf/toml/decode | 69.2 | 53.9 | 0.778 |
| bench/perf/toml/encode | 39.6 | 16.0 | 0.403 |
