kind: perf
module: x509
result: pass
commit: 31f6ed7cd
source: 7b4597b52fbae1a6e47c9d201f8ae77404dd117ad01717844136871d27f6c6a5
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" x509
measure: 8 cases of 1 twin directories, worst Xo / Go 0.954 over the cases above 5 ms (Proven at or under 1.05), 4m31s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/x509, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/x509/none (under 5 ms: startup) | 2.1 | 1.2 | 0.585 |
| bench/perf/x509/parse | 566.9 | 422.4 | 0.745 |
| bench/perf/x509/verify | 1067.9 | 665.5 | 0.623 |
| bench/perf/x509/verify150 | 451.9 | 278.9 | 0.617 |
| bench/perf/x509/pool150 | 453.5 | 275.6 | 0.607 |
| bench/perf/x509/pool5k | 797.9 | 606.6 | 0.760 |
| bench/perf/x509/create | 1118.9 | 1066.6 | 0.954 |
| bench/perf/x509/crl | 613.7 | 155.6 | 0.253 |
