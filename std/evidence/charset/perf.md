kind: perf
module: charset
result: pass
commit: 31f6ed7cd
source: 4d2081ffec2411695149d5f663c86a74cf384004e18f6de3e1e716dc8c85257e
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" charset
measure: 5 cases of 1 twin directories, worst Xo / Go 0.728 over the cases above 5 ms (Proven at or under 1.05), 14s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/charset, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/charset/none | 9.7 | 6.8 | 0.693 |
| bench/perf/charset/utf16_encode | 47.0 | 34.3 | 0.728 |
| bench/perf/charset/utf16_decode | 45.5 | 30.8 | 0.676 |
| bench/perf/charset/w1252_decode | 33.8 | 22.2 | 0.652 |
| bench/perf/charset/w1252_encode | 56.1 | 29.3 | 0.523 |
