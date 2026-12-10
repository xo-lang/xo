kind: perf
module: protojson
result: pass
commit: 31f6ed7cd
source: c1ea28b424037a2b1a2c382cfb2342064251cb71bc49352f3e1cf028aef3f2c1
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" protojson
measure: 3 cases of 1 twin directories, worst Xo / Go 0.987 over the cases above 5 ms (Proven at or under 1.05), 18s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/protojson, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/protojson/none (under 5 ms: startup) | 2.3 | 1.6 | 0.679 |
| bench/perf/protojson/marshal | 61.2 | 60.7 | 0.987 |
| bench/perf/protojson/unmarshal | 124.3 | 113.4 | 0.912 |
