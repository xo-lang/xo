kind: perf
module: path
result: pass
commit: 28cc37dd4
source: ce2f3e38e58e62eddd6bc3738cf0504b8b3ac4361a0e251b4fc9a9e6c9f9716e
date: 2026-12-15
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" path
measure: 4 cases of 1 twin directories, worst Xo / Go 0.979 over the cases above 5 ms (Proven at or under 1.05), 10s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/path, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/path/clean | 9.1 | 5.7 | 0.622 |
| bench/perf/path/join | 22.8 | 15.7 | 0.688 |
| bench/perf/path/parts | 7.6 | 6.4 | 0.837 |
| bench/perf/path/match | 6.1 | 5.9 | 0.979 |
