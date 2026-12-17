kind: perf
module: adler32
result: pass
commit: d764b6ea6
source: c6f3a061a7a453ab1536c3492464dc39c669068b917d6f6bfb0487c7d7211945
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" adler32
measure: 4 cases of 1 twin directories, worst Xo / Go 0.861 over the cases above 5 ms (Proven at or under 1.05), 9s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/adler32, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/adler32/none (under 5 ms: startup) | 1.8 | 1.2 | 0.657 |
| bench/perf/adler32/sum | 56.0 | 28.8 | 0.515 |
| bench/perf/adler32/keys | 16.4 | 14.2 | 0.861 |
| bench/perf/adler32/update | 30.0 | 15.7 | 0.529 |
