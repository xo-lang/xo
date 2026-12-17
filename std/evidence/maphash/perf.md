kind: perf
module: maphash
result: fail
commit: 68f3361fc
source: 2f9009f948c278d31489563316a860bade075c814ee97647814d4e7c83c32ee4
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" maphash
measure: 5 cases of 1 twin directories, worst Xo / Go 1.230 over the cases above 5 ms (Proven at or under 1.05), 14s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/maphash, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/maphash/none (under 5 ms: startup) | 1.8 | 1.2 | 0.669 |
| bench/perf/maphash/bytes | 6.9 | 8.5 | 1.230 |
| bench/perf/maphash/write | 4.6 | 5.4 | 1.151 |
| bench/perf/maphash/string | 5.1 | 5.7 | 1.117 |
| bench/perf/maphash/comparable | 5.2 | 2.8 | 0.527 |
