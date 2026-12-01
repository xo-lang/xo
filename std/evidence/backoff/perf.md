kind: perf
module: backoff
result: pass
commit: 429b479da
source: 1490673e0a86031367cf9238ee751597caa3c71eddfd9299619f037af8e7a787
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" backoff
measure: 3 cases of 1 twin directories, worst Xo / Go 0.776 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/backoff, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/backoff/none (under 5 ms: startup) | 1.5 | 1.2 | 0.802 |
| bench/perf/backoff/schedule | 46.4 | 34.2 | 0.736 |
| bench/perf/backoff/jitter | 47.1 | 36.7 | 0.776 |
