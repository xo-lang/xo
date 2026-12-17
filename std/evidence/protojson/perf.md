kind: perf
module: protojson
result: pass
commit: f3247f7eb
source: c1ea28b424037a2b1a2c382cfb2342064251cb71bc49352f3e1cf028aef3f2c1
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" protojson
measure: 3 cases of 1 twin directories, worst Xo / Go 0.817 over the cases above 5 ms (Proven at or under 1.05), 17s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/protojson, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/protojson/none (under 5 ms: startup) | 2.3 | 1.4 | 0.596 |
| bench/perf/protojson/marshal | 64.1 | 50.3 | 0.783 |
| bench/perf/protojson/unmarshal | 121.2 | 98.5 | 0.817 |
