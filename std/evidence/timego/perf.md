kind: perf
module: timego
result: pass
commit: 520bc4cd4
source: 1ae6a3db14ed6f0a18caff03ccc147d2d0910a2391c30af4cb32d00140f075fb
date: 2026-12-08
host: linux/arm64 host 2
arch: linux/arm64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/arm64 host 2" timego
measure: 3 cases of 1 twin directories, worst Xo / Go 0.893 over the cases above 5 ms (Proven at or under 1.05), 7s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/timego, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/timego/none (under 5 ms: startup) | 0.5 | 0.4 | 0.833 |
| bench/perf/timego/format | 30.8 | 27.7 | 0.893 |
| bench/perf/timego/parse | 7.9 | 6.8 | 0.859 |
