kind: perf
module: brotli
result: pass
commit: 31f6ed7cd
source: 04384879cc95e62bb7af7ccf2bc7f3d833d6a5c57c9ab8285fb01a0b71b83a29
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from darwin/arm64 (darwin/arm64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" brotli
measure: 7 cases of 1 twin directories, worst Xo / Go 1.031 over the cases above 5 ms (Proven at or under 1.05), 35s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/brotli, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/brotli/none (under 5 ms: startup) | 2.2 | 1.2 | 0.565 |
| bench/perf/brotli/text | 66.5 | 64.3 | 0.969 |
| bench/perf/brotli/html | 36.9 | 28.9 | 0.781 |
| bench/perf/brotli/mixed | 29.6 | 30.5 | 1.031 |
| bench/perf/brotli/enc1 | 71.3 | 23.0 | 0.323 |
| bench/perf/brotli/enc6 | 45.3 | 32.9 | 0.728 |
| bench/perf/brotli/enc11 | 238.1 | 235.6 | 0.989 |
