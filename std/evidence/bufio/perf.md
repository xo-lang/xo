kind: perf
module: bufio
result: pass
commit: f7ee6fc14
source: 8291c56ed4d24131d08ad6d3e72289378e54e3c94731c13249f774b5d1564fc3
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
replaces: a row from darwin/arm64 (darwin/arm64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" bufio
measure: 4 cases of 1 twin directories, worst Xo / Go 0.698 over the cases above 5 ms (Proven at or under 1.05), 10s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/bufio, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/bufio/none | 30.3 | 20.4 | 0.666 |
| bench/perf/bufio/lines | 41.0 | 27.3 | 0.666 |
| bench/perf/bufio/until | 52.3 | 31.7 | 0.606 |
| bench/perf/bufio/exact | 31.9 | 22.2 | 0.698 |
