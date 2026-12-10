kind: perf
module: crc32
result: pass
commit: 205ff70c8
source: 773e10ea591063fceeddf5f0f5a700d802b993d6f527456f78268bbb0a951fdc
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" crc32
measure: 6 cases of 1 twin directories, worst Xo / Go 1.045 over the cases above 5 ms (Proven at or under 1.05), 13s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/crc32, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/crc32/none (under 5 ms: startup) | 1.8 | 1.4 | 0.756 |
| bench/perf/crc32/crc32 | 5.5 | 5.7 | 1.016 |
| bench/perf/crc32/crc32c | 5.8 | 5.4 | 0.907 |
| bench/perf/crc32/keys | 27.0 | 27.2 | 1.010 |
| bench/perf/crc32/keysc | 12.1 | 11.7 | 0.971 |
| bench/perf/crc32/update | 7.3 | 7.8 | 1.045 |
