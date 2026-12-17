kind: perf
module: migrate
result: pass
commit: 391c8c3f4
source: 8c6f01bba4753b134d51b4ad5df975283dac6e52a52eb91c19d84bdb8a7af0c5
date: 2026-12-11
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" migrate
measure: 2 cases of 1 twin directories, worst Xo / Go 0.592 over the cases above 5 ms (Proven at or under 1.05), 20s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/migrate, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/migrate/none (under 5 ms: startup) | 1.5 | 1.2 | 0.795 |
| bench/perf/migrate/parse | 301.5 | 180.3 | 0.592 |
