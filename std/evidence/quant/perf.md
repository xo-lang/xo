kind: perf
module: quant
result: fail
commit: 1c46bf386
source: bfb9973ecc9c7cb0ec562c1e72475a77149402cea96a2b8ba291825d6c55b504
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" quant
measure: 5 cases of 1 twin directories, worst Xo / Go 3.225 over the cases above 5 ms (Proven at or under 1.05), 13s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/quant, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/quant/none (under 5 ms: startup) | 3.7 | 4.3 | 1.199 |
| bench/perf/quant/encode | 30.1 | 26.1 | 0.867 |
| bench/perf/quant/decode_e4m3 | 15.0 | 48.2 | 3.225 |
| bench/perf/quant/decode_e5m2 | 17.2 | 28.2 | 1.632 |
| bench/perf/quant/roundtrip | 67.9 | 70.1 | 1.033 |
