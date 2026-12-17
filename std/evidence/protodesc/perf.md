kind: perf
module: protodesc
result: pass
commit: 31f6ed7cd
source: 85cedf1d5fb7224dcf39ed5d5da9c8f70eaf32ba0e799b5b3f26846c13f2477e
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" protodesc
measure: 3 cases of 1 twin directories, worst Xo / Go 0.830 over the cases above 5 ms (Proven at or under 1.05), 16s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/protodesc, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/protodesc/none (under 5 ms: startup) | 1.7 | 1.2 | 0.662 |
| bench/perf/protodesc/decode | 141.8 | 91.4 | 0.644 |
| bench/perf/protodesc/encode | 56.5 | 47.0 | 0.830 |
