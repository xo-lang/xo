kind: perf
module: quant
result: fail
commit: 44e33845f
source: b68d2e2e2bccbf9dc8715e09fdfa0d0a641b754ced49ebe31c8938fa7fb4fc54
date: 2026-12-09
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" quant
measure: 5 cases of 1 twin directories, worst Xo / Go 3.016 over the cases above 5 ms (Proven at or under 1.05), 13s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/quant, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/quant/none (under 5 ms: startup) | 3.7 | 4.2 | 1.141 |
| bench/perf/quant/encode | 30.4 | 26.6 | 0.873 |
| bench/perf/quant/decode_e4m3 | 15.2 | 45.5 | 3.016 |
| bench/perf/quant/decode_e5m2 | 18.7 | 27.8 | 1.490 |
| bench/perf/quant/roundtrip | 67.7 | 70.9 | 1.046 |

blocked: the remaining decode gap is codegen, tracked as xw #1872 (the
Float32 f64 round trip in e4m3_value's inlined decode); the none row is
like for like since the Go twin builds its input with bytes.Buffer
Grow+WriteByte as the Xo side uses BytesBuilder (1.653 -> 1.141).
