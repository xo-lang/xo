kind: perf
module: csv
result: pass
commit: 92882535c
source: 0d21951aad72463ccd1ca57f473f066f703965afdb07f93cec594f84428f3806
date: 2026-12-01
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" csv
measure: 4 cases of 1 twin directories, worst Xo / Go 0.949 over the cases above 5 ms (Proven at or under 1.05), 11s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/csv, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/csv/none (under 5 ms: startup) | 4.7 | 2.5 | 0.549 |
| bench/perf/csv/parse | 40.1 | 25.6 | 0.639 |
| bench/perf/csv/format | 41.7 | 37.1 | 0.900 |
| bench/perf/csv/reader | 34.1 | 32.3 | 0.949 |
