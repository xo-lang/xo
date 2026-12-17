kind: perf
module: x509
result: pass
commit: bd45cebe9
source: 4c05c16d67628b4a387b3c17bfc2e551170828b0601af16b4e62b29bdf7c7388
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" x509
measure: 8 cases of 1 twin directories, worst Xo / Go 0.927 over the cases above 5 ms (Proven at or under 1.05), 4m35s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/x509, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/x509/none (under 5 ms: startup) | 2.2 | 1.1 | 0.493 |
| bench/perf/x509/parse | 603.9 | 408.9 | 0.675 |
| bench/perf/x509/verify | 1104.0 | 651.1 | 0.590 |
| bench/perf/x509/verify150 | 466.0 | 272.1 | 0.585 |
| bench/perf/x509/pool150 | 466.1 | 269.6 | 0.579 |
| bench/perf/x509/pool5k | 802.8 | 593.5 | 0.738 |
| bench/perf/x509/create | 1132.6 | 1050.3 | 0.927 |
| bench/perf/x509/crl | 700.3 | 154.4 | 0.220 |
