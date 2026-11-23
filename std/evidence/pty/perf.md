kind: perf
module: pty
result: pass
commit: f98c5cf58
source: 112f4cd9cddcaf95a4b6d6330d9e521e2dc950844ad24984913afe2f1abc3f9f
date: 2026-11-23
host: linux/arm64 host 2
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/arm64 host 2" pty
measure: 6 cases of 1 twin directories, worst Xo / Go 1.046 over the cases above 5 ms (Proven at or under 1.05), 2m25s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/pty, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/pty/none (under 5 ms: startup) | 0.4 | 0.4 | 0.873 |
| bench/perf/pty/open | 35.0 | 27.3 | 0.779 |
| bench/perf/pty/size | 110.5 | 49.1 | 0.445 |
| bench/perf/pty/echo | 1117.4 | 1175.7 | 1.046 |
| bench/perf/pty/diag_echo_blocking (diagnostic, not judged) | 804.7 | 1178.6 | 1.462 |
| bench/perf/pty/spawn | 59.3 | 57.5 | 0.968 |
