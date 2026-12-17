kind: perf
module: protowkt
result: pass
commit: 31f6ed7cd
source: cbebfca0c3f1b6e06ba34ae89a351bc1fad091b4419400f3e2a38a976054142e
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" protowkt
measure: 3 cases of 1 twin directories, worst Xo / Go 0.432 over the cases above 5 ms (Proven at or under 1.05), 40s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/protowkt, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/protowkt/none (under 5 ms: startup) | 1.8 | 1.1 | 0.633 |
| bench/perf/protowkt/timestamp | 146.5 | 27.8 | 0.190 |
| bench/perf/protowkt/struct | 654.9 | 283.2 | 0.432 |
