kind: perf
module: crc32
result: fail
commit: 31f6ed7cd
source: c28ffd513c98b7fc8870b3c125dda16aa15abee4a13b6638cf9d7d29be1218fc
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" crc32
measure: 6 cases of 1 twin directories, worst Xo / Go 1.072 over the cases above 5 ms (Proven at or under 1.05), 13s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/crc32, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/crc32/none (under 5 ms: startup) | 1.8 | 1.3 | 0.745 |
| bench/perf/crc32/crc32 | 5.5 | 5.7 | 1.018 |
| bench/perf/crc32/crc32c | 5.9 | 5.3 | 0.891 |
| bench/perf/crc32/keys | 27.1 | 27.3 | 1.011 |
| bench/perf/crc32/keysc | 12.2 | 11.8 | 0.963 |
| bench/perf/crc32/update | 7.3 | 7.9 | 1.072 |
