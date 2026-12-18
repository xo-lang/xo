kind: perf
module: quant
result: pass
commit: f0510b302
source: 51afce66afcc09cfe56970354f5c128c8964f9532cf4057b0d17450209358e36
date: 2026-12-18
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" quant
measure: 6 cases of 1 twin directories, worst Xo / Go 1.028 over the cases above 5 ms (Proven at or under 1.05), 14s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/quant, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/quant/none (under 5 ms: startup) | 3.9 | 1.9 | 0.505 |
| bench/perf/quant/encode | 30.9 | 27.7 | 0.896 |
| bench/perf/quant/decode_e4m3 | 14.8 | 12.0 | 0.814 |
| bench/perf/quant/decode_e5m2 | 19.1 | 14.0 | 0.735 |
| bench/perf/quant/roundtrip | 68.0 | 69.9 | 1.028 |
| bench/perf/quant/matvec_q4 | 13.5 | 13.6 | 1.008 |
