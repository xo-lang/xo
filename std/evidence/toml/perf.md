kind: perf
module: toml
result: pass
commit: 4bbdcf201
source: 55aeeda4d64c4f9468662225f41d2f8772bfb1cd4e83f2ec2f4fcc69e25179fe
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" toml
measure: 3 cases of 1 twin directories, worst Xo / Go 0.831 over the cases above 5 ms (Proven at or under 1.05), 10s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/toml, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/toml/none (under 5 ms: startup) | 1.6 | 1.2 | 0.788 |
| bench/perf/toml/decode | 66.4 | 55.2 | 0.831 |
| bench/perf/toml/encode | 38.8 | 16.5 | 0.422 |
