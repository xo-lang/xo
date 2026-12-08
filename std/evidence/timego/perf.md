kind: perf
module: timego
result: fail
commit: 83522bb87
source: 1ae6a3db14ed6f0a18caff03ccc147d2d0910a2391c30af4cb32d00140f075fb
date: 2026-12-08
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" timego
measure: 3 cases of 1 twin directories, worst Xo / Go 1.112 over the cases above 5 ms (Proven at or under 1.05), 8s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/timego, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/timego/none (under 5 ms: startup) | 1.5 | 1.3 | 0.852 |
| bench/perf/timego/format | 37.2 | 39.0 | 1.047 |
| bench/perf/timego/parse | 9.8 | 10.8 | 1.112 |
