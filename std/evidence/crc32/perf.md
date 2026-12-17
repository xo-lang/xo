kind: perf
module: crc32
result: pass
commit: 28cc37dd4
source: 773e10ea591063fceeddf5f0f5a700d802b993d6f527456f78268bbb0a951fdc
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" crc32
measure: 6 cases of 1 twin directories, worst Xo / Go 1.010 over the cases above 5 ms (Proven at or under 1.05), 13s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/crc32, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/crc32/none (under 5 ms: startup) | 1.9 | 1.2 | 0.616 |
| bench/perf/crc32/crc32 | 5.7 | 5.6 | 0.980 |
| bench/perf/crc32/crc32c | 6.0 | 6.0 | 0.996 |
| bench/perf/crc32/keys | 27.2 | 27.1 | 0.998 |
| bench/perf/crc32/keysc | 12.1 | 11.5 | 0.953 |
| bench/perf/crc32/update | 7.5 | 7.6 | 1.010 |
