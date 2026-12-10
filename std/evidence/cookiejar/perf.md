kind: perf
module: cookiejar
result: pass
commit: c8d39f952
source: 896e03188021ef1ef0b0c48da8a6de7603b0e4e47905924e45efde26fa9854d7
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" cookiejar
measure: 4 cases of 1 twin directories, worst Xo / Go 0.925 over the cases above 5 ms (Proven at or under 1.05), 34s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/cookiejar, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/cookiejar/none (under 5 ms: startup) | 2.2 | 1.2 | 0.564 |
| bench/perf/cookiejar/set | 83.6 | 62.9 | 0.757 |
| bench/perf/cookiejar/get | 151.6 | 136.4 | 0.904 |
| bench/perf/cookiejar/both | 253.8 | 235.3 | 0.925 |
