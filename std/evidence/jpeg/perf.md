kind: perf
module: jpeg
result: fail
commit: e28a158a1
source: 4226213127a82e713e3658a71cd0fb2997114bc79e7e456287627a7bc56fb333
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" jpeg
measure: 5 cases of 1 twin directories, worst Xo / Go 1.059 over the cases above 5 ms (Proven at or under 1.05), 30s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jpeg, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jpeg/decode | 104.4 | 103.7 | 0.994 |
| bench/perf/jpeg/rgba | 125.0 | 132.1 | 1.059 |
| bench/perf/jpeg/none (under 5 ms: startup) | 1.5 | 1.2 | 0.791 |
| bench/perf/jpeg/encode | 98.8 | 68.0 | 0.688 |
| bench/perf/jpeg/encrgba | 113.3 | 85.1 | 0.752 |
