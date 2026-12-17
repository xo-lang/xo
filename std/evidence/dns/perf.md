kind: perf
module: dns
result: pass
commit: 31f6ed7cd
source: 24c0086c73a58b45eb9d5becd51c1f53277e68f18eaf41014dc998f245edfa98
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from darwin/arm64 (macOS 27.2), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" dns
measure: 2 cases of 1 twin directories, worst Xo / Go 0.804 over the cases above 5 ms (Proven at or under 1.05), 8s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/dns, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/dns/none (under 5 ms: startup) | 2.0 | 1.4 | 0.691 |
| bench/perf/dns/mx | 57.5 | 45.8 | 0.804 |
