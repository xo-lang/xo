kind: perf
module: proctree
result: pass
commit: 5bc100489
source: 0ec21178f72227ffd8f0f95e774d4b471ca2cb5f8f5f53d5c95eae569f68764e
date: 2026-12-12
host: linux/arm64 host 2
arch: linux/arm64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/arm64 host 2" proctree
measure: 4 cases of 1 twin directories, worst Xo / Go 0.618 over the cases above 5 ms (Proven at or under 1.05), 8s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/proctree, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/proctree/none (under 5 ms: startup) | 0.4 | 0.4 | 0.859 |
| bench/perf/proctree/spawnkill | 42.5 | 26.3 | 0.618 |
| bench/perf/proctree/list | 36.1 | 16.2 | 0.450 |
| bench/perf/proctree/descendants | 42.3 | 19.1 | 0.456 |
