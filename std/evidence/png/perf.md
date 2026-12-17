kind: perf
module: png
result: pass
commit: 28cc37dd4
source: 8e9f5b0475563d07140a6fed4389d73e4f22d94ab496d796aabdbca60c2e042e
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" png
measure: 3 cases of 1 twin directories, worst Xo / Go 0.955 over the cases above 5 ms (Proven at or under 1.05), 32s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/png, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/png/encode | 371.3 | 335.5 | 0.904 |
| bench/perf/png/decode | 69.3 | 66.0 | 0.955 |
| bench/perf/png/none | 45.1 | 41.1 | 0.911 |
