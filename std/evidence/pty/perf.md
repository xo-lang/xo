kind: perf
module: pty
result: pass
commit: 31f6ed7cd
source: c5b35ced1a489c0b3bd23f0fd7313369e61aacf81879ceb8a2c331e522a941d5
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" pty
measure: 6 cases of 1 twin directories, worst Xo / Go 0.939 over the cases above 5 ms (Proven at or under 1.05), 5m48s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/pty, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/pty/none (under 5 ms: startup) | 1.6 | 1.2 | 0.762 |
| bench/perf/pty/open | 183.5 | 161.1 | 0.875 |
| bench/perf/pty/size | 217.6 | 121.0 | 0.552 |
| bench/perf/pty/echo | 3057.5 | 2316.5 | 0.764 |
| bench/perf/pty/diag_echo_blocking (diagnostic, not judged) | 2292.1 | 2283.7 | 0.998 |
| bench/perf/pty/spawn | 185.3 | 174.4 | 0.939 |
