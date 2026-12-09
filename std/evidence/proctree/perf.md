kind: perf
module: proctree
result: pass
commit: f471a9a81
source: 3d331e41d79645336bf604dfcb14f97948bc5a63aac6575949444e07b702c59d
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" proctree
measure: 4 cases of 1 twin directories, worst Xo / Go 0.709 over the cases above 5 ms (Proven at or under 1.05), 21s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/proctree, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/proctree/none (under 5 ms: startup) | 1.5 | 1.2 | 0.790 |
| bench/perf/proctree/spawnkill | 117.7 | 83.7 | 0.709 |
| bench/perf/proctree/list | 106.7 | 66.5 | 0.625 |
| bench/perf/proctree/descendants | 127.3 | 79.5 | 0.625 |
