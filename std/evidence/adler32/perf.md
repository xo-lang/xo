kind: perf
module: adler32
result: pass
commit: 6cd740176
source: 54f72531a5f1f9d4871ed16ac339b5540fa4923d347798343fae5b9fd33b15c3
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" adler32
measure: 4 cases of 1 twin directories, worst Xo / Go 0.855 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/adler32, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/adler32/none (under 5 ms: startup) | 1.8 | 1.2 | 0.658 |
| bench/perf/adler32/sum | 55.9 | 29.0 | 0.516 |
| bench/perf/adler32/keys | 16.6 | 14.2 | 0.855 |
| bench/perf/adler32/update | 30.3 | 15.6 | 0.516 |
