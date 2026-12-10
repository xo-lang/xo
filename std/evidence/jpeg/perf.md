kind: perf
module: jpeg
result: fail
commit: 31f6ed7cd
source: 72c860ac4f79f0fd5cc1c3a030d12aff98520b8974dffe8fc622a72ecc66cbed
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" jpeg
measure: 5 cases of 1 twin directories, worst Xo / Go 1.377 over the cases above 5 ms (Proven at or under 1.05), 32s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jpeg, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jpeg/decode | 104.5 | 103.6 | 0.995 |
| bench/perf/jpeg/rgba | 125.8 | 173.3 | 1.377 |
| bench/perf/jpeg/none (under 5 ms: startup) | 1.5 | 1.2 | 0.777 |
| bench/perf/jpeg/encode | 98.7 | 68.7 | 0.696 |
| bench/perf/jpeg/encrgba | 113.4 | 86.3 | 0.762 |
