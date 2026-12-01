kind: perf
module: pty
result: pass
commit: 429b479da
source: 42157d6864784c623bcd1979a154c5b1b3d7ba6ce273dad9f9caf367449f2d10
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" pty
measure: 6 cases of 1 twin directories, worst Xo / Go 0.980 over the cases above 5 ms (Proven at or under 1.05), 5m37s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/pty, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/pty/none (under 5 ms: startup) | 1.6 | 1.2 | 0.769 |
| bench/perf/pty/open | 184.1 | 161.8 | 0.879 |
| bench/perf/pty/size | 218.3 | 120.1 | 0.549 |
| bench/perf/pty/echo | 2965.8 | 2238.1 | 0.755 |
| bench/perf/pty/diag_echo_blocking (diagnostic, not judged) | 2207.4 | 2206.1 | 1.000 |
| bench/perf/pty/spawn | 202.2 | 197.9 | 0.980 |
