kind: perf
module: bcrypt
result: fail
commit: 83522bb87
source: 66953e545bf1dd60107816d13dd5b719d70811cbf31747cc45bd7a3920177223
date: 2026-12-08
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" bcrypt
measure: 3 cases of 1 twin directories, worst Xo / Go 1.068 over the cases above 5 ms (Proven at or under 1.05), 1m46s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/bcrypt, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/bcrypt/none (under 5 ms: startup) | 1.5 | 1.2 | 0.783 |
| bench/perf/bcrypt/hash | 798.1 | 851.8 | 1.067 |
| bench/perf/bcrypt/compare | 796.5 | 850.7 | 1.068 |
