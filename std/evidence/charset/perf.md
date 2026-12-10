kind: perf
module: charset
result: pass
commit: c8d39f952
source: 4d2081ffec2411695149d5f663c86a74cf384004e18f6de3e1e716dc8c85257e
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" charset
measure: 5 cases of 1 twin directories, worst Xo / Go 0.757 over the cases above 5 ms (Proven at or under 1.05), 12s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/charset, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/charset/none | 10.1 | 7.4 | 0.724 |
| bench/perf/charset/utf16_encode | 47.7 | 36.0 | 0.757 |
| bench/perf/charset/utf16_decode | 45.1 | 31.5 | 0.699 |
| bench/perf/charset/w1252_decode | 33.9 | 20.8 | 0.611 |
| bench/perf/charset/w1252_encode | 57.2 | 30.3 | 0.532 |
