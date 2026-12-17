kind: perf
module: crc64
result: pass
commit: e70a24785
source: 3bd2152457fa866fea42d7ce226f5e0ed10c3d399dff43376e90ef16b1c1f199
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" crc64
measure: 4 cases of 1 twin directories, worst Xo / Go 0.952 over the cases above 5 ms (Proven at or under 1.05), 17s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/crc64, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/crc64/none (under 5 ms: startup) | 1.7 | 1.2 | 0.678 |
| bench/perf/crc64/sum | 104.4 | 99.2 | 0.952 |
| bench/perf/crc64/keys | 60.6 | 21.9 | 0.359 |
| bench/perf/crc64/update | 54.7 | 50.7 | 0.922 |
