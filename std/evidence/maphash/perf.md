kind: perf
module: maphash
result: pass
commit: 4cbb97546
source: f5af33bb59b41c7f16791db68bb6a72926d830fe8a0ce3740801caaa391f2a8a
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" maphash
measure: 5 cases of 1 twin directories, worst Xo / Go 0.739 over the cases above 5 ms (Proven at or under 1.05), 14s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/maphash, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/maphash/none (under 5 ms: startup) | 1.8 | 1.2 | 0.661 |
| bench/perf/maphash/bytes | 6.8 | 5.0 | 0.739 |
| bench/perf/maphash/write (under 5 ms: startup) | 4.7 | 3.1 | 0.666 |
| bench/perf/maphash/string | 5.0 | 3.5 | 0.693 |
| bench/perf/maphash/comparable | 5.2 | 2.8 | 0.539 |
