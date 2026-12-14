kind: perf
module: quant
result: pass
commit: 3c18cc129
source: 89b7fe49f8c0d6fc6674be17b309b9f736b5c0593a9c226034a62ad9c08626a3
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" quant
measure: 5 cases of 1 twin directories, worst Xo / Go 1.037 over the cases above 5 ms (Proven at or under 1.05), 13s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/quant, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/quant/none (under 5 ms: startup) | 3.4 | 1.9 | 0.559 |
| bench/perf/quant/encode | 30.3 | 27.3 | 0.901 |
| bench/perf/quant/decode_e4m3 | 15.0 | 12.2 | 0.821 |
| bench/perf/quant/decode_e5m2 | 17.4 | 13.4 | 0.769 |
| bench/perf/quant/roundtrip | 68.1 | 70.6 | 1.037 |
