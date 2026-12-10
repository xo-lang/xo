kind: perf
module: safetensors
result: pass
commit: 31f6ed7cd
source: 06bc1e2b3fd5a746f7c75a5ecd4b41fee292e0ec2ff3fe4a2e8c86edf6cca11c
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" safetensors
measure: 3 cases of 1 twin directories, worst Xo / Go 0.932 over the cases above 5 ms (Proven at or under 1.05), 8s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/safetensors, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/safetensors/none | 11.4 | 10.6 | 0.932 |
| bench/perf/safetensors/load | 83.1 | 29.2 | 0.352 |
| bench/perf/safetensors/floats | 17.9 | 15.2 | 0.841 |
