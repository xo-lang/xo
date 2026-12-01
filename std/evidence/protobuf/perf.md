kind: perf
module: protobuf
result: pass
commit: 92882535c
source: 60304805bf37b3c5deea63383cba965beb1f1a614dd538624505c54449ececc3
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" protobuf
measure: 3 cases of 1 twin directories, worst Xo / Go 0.490 over the cases above 5 ms (Proven at or under 1.05), 8s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/protobuf, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/protobuf/none (under 5 ms: startup) | 1.7 | 1.2 | 0.708 |
| bench/perf/protobuf/unmarshal | 53.0 | 23.7 | 0.450 |
| bench/perf/protobuf/marshal | 25.1 | 12.2 | 0.490 |
