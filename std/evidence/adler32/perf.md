kind: perf
module: adler32
result: fail
commit: 6bf8dd818
source: 7a093540eda6fdde5f117a3490f0ab75e04c33f106d4c56a67a0d9c0ae886e68
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" adler32
measure: 4 cases of 1 twin directories, worst Xo / Go 1.182 over the cases above 5 ms (Proven at or under 1.05), 12s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/adler32, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/adler32/none (under 5 ms: startup) | 1.8 | 1.2 | 0.671 |
| bench/perf/adler32/sum | 56.0 | 63.8 | 1.139 |
| bench/perf/adler32/keys | 16.3 | 19.2 | 1.182 |
| bench/perf/adler32/update | 29.9 | 34.3 | 1.146 |
