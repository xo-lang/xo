kind: perf
module: archive
result: pass
commit: 0b879d80a
source: 52e73e943fa848d6e38cef79dcead49b2776d02cfc05dd6fae8480b4e1d15f55
date: 2026-12-10
host: darwin/arm64
arch: darwin/arm64
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" archive
measure: 8 cases of 1 twin directories, worst Xo / Go 0.908 over the cases above 5 ms (Proven at or under 1.05), 1m24s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/archive, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/archive/none | 5.1 | 4.5 | 0.887 |
| bench/perf/archive/tar | 24.5 | 12.6 | 0.508 |
| bench/perf/archive/untar | 36.7 | 12.2 | 0.326 |
| bench/perf/archive/zip | 488.8 | 446.1 | 0.908 |
| bench/perf/archive/unzip | 101.3 | 80.8 | 0.794 |
| bench/perf/archive/zip_reader | 99.7 | 79.9 | 0.804 |
| bench/perf/archive/zip_writer | 517.7 | 462.8 | 0.891 |
| bench/perf/archive/zip_open | 118.7 | 92.9 | 0.787 |
