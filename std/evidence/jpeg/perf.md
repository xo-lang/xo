kind: perf
module: jpeg
result: pass
commit: f9daf1a6b
source: d3c8bcd2894d3b96ed09199c0397ec511f6a4ec3aee289edfe2931a8138b9775
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" jpeg
measure: 5 cases of 1 twin directories, worst Xo / Go 1.029 over the cases above 5 ms (Proven at or under 1.05), 30s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jpeg, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jpeg/decode | 104.1 | 106.9 | 1.029 |
| bench/perf/jpeg/rgba | 125.5 | 128.0 | 1.019 |
| bench/perf/jpeg/none (under 5 ms: startup) | 1.5 | 1.2 | 0.794 |
| bench/perf/jpeg/encode | 98.6 | 68.9 | 0.698 |
| bench/perf/jpeg/encrgba | 113.3 | 86.3 | 0.762 |
