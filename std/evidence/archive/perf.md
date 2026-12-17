kind: perf
module: archive
result: pass
commit: f7ee6fc14
source: 1facc1f3fb7cba41d840d0b692c3fc2e2c19a394382d8a2f113a59f3232e8005
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
replaces: a row from darwin/arm64 (darwin/arm64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" archive
measure: 8 cases of 1 twin directories, worst Xo / Go 1.000 over the cases above 5 ms (Proven at or under 1.05), 1m31s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/archive, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/archive/none (under 5 ms: startup) | 2.5 | 1.4 | 0.547 |
| bench/perf/archive/tar | 30.2 | 8.0 | 0.266 |
| bench/perf/archive/untar | 43.2 | 9.0 | 0.209 |
| bench/perf/archive/zip | 468.9 | 456.8 | 0.973 |
| bench/perf/archive/unzip | 110.7 | 78.4 | 0.710 |
| bench/perf/archive/zip_reader | 110.1 | 77.4 | 0.702 |
| bench/perf/archive/zip_writer | 572.2 | 574.4 | 1.000 |
| bench/perf/archive/zip_open | 130.2 | 91.8 | 0.704 |
