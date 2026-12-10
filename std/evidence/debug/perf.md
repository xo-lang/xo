kind: perf
module: debug
result: pass
commit: 31f6ed7cd
source: 2c23e127009a998a129190d32863a117bc7b29639499eb2299413145a5cbfb2a
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" debug
measure: 4 cases of 1 twin directories, worst Xo / Go 0.890 over the cases above 5 ms (Proven at or under 1.05), 1m0s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/debug, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/debug/none (under 5 ms: startup) | 2.1 | 1.2 | 0.578 |
| bench/perf/debug/refused | 435.9 | 107.7 | 0.247 |
| bench/perf/debug/sched | 494.4 | 191.0 | 0.389 |
| bench/perf/debug/mem | 268.9 | 239.7 | 0.890 |
