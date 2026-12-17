kind: perf
module: debug
result: pass
commit: 02975987d
source: ca1aeba536f7d6b604459e93aa1d07e50f7488999c00a4d92b76be565a22bf25
date: 2026-12-11
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" debug
measure: 4 cases of 1 twin directories, worst Xo / Go 0.885 over the cases above 5 ms (Proven at or under 1.05), 59s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/debug, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/debug/none (under 5 ms: startup) | 2.0 | 1.2 | 0.573 |
| bench/perf/debug/refused | 435.3 | 110.9 | 0.256 |
| bench/perf/debug/sched | 477.2 | 185.5 | 0.389 |
| bench/perf/debug/mem | 271.0 | 240.1 | 0.885 |
