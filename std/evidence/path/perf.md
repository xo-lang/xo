kind: perf
module: path
result: pass
commit: b3972198f
source: ce2f3e38e58e62eddd6bc3738cf0504b8b3ac4361a0e251b4fc9a9e6c9f9716e
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" path
measure: 4 cases of 1 twin directories, worst Xo / Go 1.007 over the cases above 5 ms (Proven at or under 1.05), 10s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/path, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/path/clean | 8.4 | 5.7 | 0.670 |
| bench/perf/path/join | 19.9 | 15.7 | 0.803 |
| bench/perf/path/parts | 7.6 | 6.2 | 0.830 |
| bench/perf/path/match | 5.9 | 6.0 | 1.007 |
