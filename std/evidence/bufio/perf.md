kind: perf
module: bufio
result: pass
commit: 35bd68b75
source: b73395b0d06fa722309e46e884633a4d2b8dabae0194508599f1e7820af5a968
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" bufio
measure: 4 cases of 1 twin directories, worst Xo / Go 0.701 over the cases above 5 ms (Proven at or under 1.05), 10s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/bufio, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/bufio/none | 29.8 | 20.6 | 0.690 |
| bench/perf/bufio/lines | 40.7 | 28.0 | 0.688 |
| bench/perf/bufio/until | 51.5 | 32.1 | 0.622 |
| bench/perf/bufio/exact | 31.6 | 22.1 | 0.701 |
