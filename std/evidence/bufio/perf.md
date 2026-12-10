kind: perf
module: bufio
result: pass
commit: 76ad5ee8b
source: 38c9cfdbaf2662c6e839a6703661ba07bd13e64a5f35112c75c2ba59142f1e3a
date: 2026-12-10
host: darwin/arm64
arch: darwin/arm64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" bufio
measure: 4 cases of 1 twin directories, worst Xo / Go 0.639 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/bufio, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/bufio/none | 32.1 | 19.3 | 0.601 |
| bench/perf/bufio/lines | 39.8 | 25.5 | 0.639 |
| bench/perf/bufio/until | 51.1 | 29.4 | 0.573 |
| bench/perf/bufio/exact | 33.1 | 20.4 | 0.618 |
