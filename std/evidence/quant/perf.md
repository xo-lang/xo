kind: perf
module: quant
result: pass
commit: 1c46bf386
source: bfb9973ecc9c7cb0ec562c1e72475a77149402cea96a2b8ba291825d6c55b504
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" quant
measure: 5 cases of 1 twin directories, worst Xo / Go 1.049 over the cases above 5 ms (Proven at or under 1.05), 13s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/quant, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/quant/none (under 5 ms: startup) | 3.3 | 2.0 | 0.608 |
| bench/perf/quant/encode | 30.2 | 27.1 | 0.893 |
| bench/perf/quant/decode_e4m3 | 15.1 | 12.4 | 0.819 |
| bench/perf/quant/decode_e5m2 | 17.6 | 14.1 | 0.802 |
| bench/perf/quant/roundtrip | 68.0 | 71.3 | 1.049 |
