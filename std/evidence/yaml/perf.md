kind: perf
module: yaml
result: pass
commit: e70a24785
source: f4f70437aae18460b9397eba908b41d3bef6c7c47def04e6152e0d3a68b13479
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" yaml
measure: 4 cases of 1 twin directories, worst Xo / Go 0.998 over the cases above 5 ms (Proven at or under 1.05), 2m2s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/yamlderive, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/yamlderive/parse | 759.8 | 759.3 | 0.998 |
| bench/perf/yamlderive/decode | 833.5 | 751.4 | 0.901 |
| bench/perf/yamlderive/encode | 409.5 | 226.9 | 0.553 |
| bench/perf/yamlderive/none (under 5 ms: startup) | 1.6 | 1.0 | 0.632 |
