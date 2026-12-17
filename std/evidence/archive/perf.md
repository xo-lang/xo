kind: perf
module: archive
result: pass
commit: 2ecfc7cfc
source: 6aefee57002b9ff5fcfb0a5ba763e774a8119dd04d4ed057aa3e377a9baeb8ef
date: 2026-12-17
host: darwin/arm64
arch: darwin/arm64
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" archive
measure: 8 cases of 1 twin directories, worst Xo / Go 0.809 over the cases above 5 ms (Proven at or under 1.05), 1m18s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/archive, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/archive/none (under 5 ms: startup) | 4.0 | 3.5 | 0.834 |
| bench/perf/archive/tar | 23.2 | 9.9 | 0.426 |
| bench/perf/archive/untar | 31.6 | 9.4 | 0.298 |
| bench/perf/archive/zip | 482.9 | 368.2 | 0.761 |
| bench/perf/archive/unzip | 93.1 | 75.4 | 0.809 |
| bench/perf/archive/zip_reader | 93.7 | 75.4 | 0.807 |
| bench/perf/archive/zip_writer | 516.7 | 406.4 | 0.787 |
| bench/perf/archive/zip_open | 110.5 | 87.7 | 0.791 |
