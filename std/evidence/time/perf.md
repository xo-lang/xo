kind: perf
module: time
result: pass
commit: 4bbdcf201
source: 8ef1b79fe4e191a4225e49127171b656b4a79a67a7cf2c709c95d678191d7298
date: 2026-12-09
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" time
measure: 7 cases of 1 twin directories, worst Xo / Go 0.843 over the cases above 5 ms (Proven at or under 1.05), 13s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/time, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/time/none (under 5 ms: startup) | 1.6 | 1.3 | 0.839 |
| bench/perf/time/format | 39.0 | 32.9 | 0.843 |
| bench/perf/time/parse | 22.5 | 10.9 | 0.494 |
| bench/perf/time/civil | 28.4 | 11.5 | 0.399 |
| bench/perf/time/duration | 17.4 | 14.4 | 0.822 |
| bench/perf/time/format_layout | 38.6 | 28.0 | 0.724 |
| bench/perf/time/parse_layout | 22.5 | 9.8 | 0.438 |
