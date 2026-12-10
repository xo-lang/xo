kind: perf
module: brotli
result: pass
commit: 76ad5ee8b
source: f1f434a3810fcb801db42c1549d0972d5729269bf74e6638064e6b0b4d2e10af
date: 2026-12-10
host: darwin/arm64
arch: darwin/arm64
replaces: a row from linux/arm64 host 2, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" brotli
measure: 7 cases of 1 twin directories, worst Xo / Go 1.004 over the cases above 5 ms (Proven at or under 1.05), 27s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/brotli, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/brotli/none (under 5 ms: startup) | 4.4 | 2.7 | 0.621 |
| bench/perf/brotli/text | 59.2 | 54.7 | 0.920 |
| bench/perf/brotli/html | 31.8 | 27.1 | 0.851 |
| bench/perf/brotli/mixed | 31.0 | 24.8 | 0.799 |
| bench/perf/brotli/enc1 | 38.6 | 21.7 | 0.569 |
| bench/perf/brotli/enc6 | 27.4 | 25.1 | 0.908 |
| bench/perf/brotli/enc11 | 190.1 | 190.8 | 1.004 |
