kind: perf
module: safetensors
result: pass
commit: 053e014ac
source: 1eef64009dcf1cee4f7b183a8e984f902b7f5cc0af80bc94f0c79d8645f7dfa0
date: 2026-11-24
host: linux/amd64 host
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" safetensors
measure: 3 cases of 1 twin directories, worst Xo / Go 0.996 over the cases above 5 ms (Proven at or under 1.05), 7s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/safetensors, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/safetensors/none | 11.5 | 10.7 | 0.931 |
| bench/perf/safetensors/load | 83.9 | 30.4 | 0.363 |
| bench/perf/safetensors/floats | 18.1 | 18.0 | 0.996 |
