kind: perf
module: quant
result: pass
commit: 58a5528c6
source: c70df27f87ad90471066cf22f556e20f0df01b7561fca63b675fb043972eb342
date: 2026-12-15
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" quant
measure: 5 cases of 1 twin directories, worst Xo / Go 1.017 over the cases above 5 ms (Proven at or under 1.05), 13s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/quant, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/quant/none (under 5 ms: startup) | 3.7 | 1.9 | 0.512 |
| bench/perf/quant/encode | 30.4 | 26.5 | 0.875 |
| bench/perf/quant/decode_e4m3 | 15.1 | 12.0 | 0.792 |
| bench/perf/quant/decode_e5m2 | 17.7 | 13.8 | 0.776 |
| bench/perf/quant/roundtrip | 68.2 | 69.5 | 1.017 |
