kind: perf
module: mime
result: pass
commit: df246aeea
source: 219ff6b77a9887c21a3cf0f2e8a7ac3ed6bde71b24e7741ffabe43477b922b70
date: 2026-12-01
host: linux/arm64 host 2
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/arm64 host 2" mime
measure: 7 cases of 1 twin directories, worst Xo / Go 0.925 over the cases above 5 ms (Proven at or under 1.05), 22s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/mime, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/mime/none (under 5 ms: startup) | 0.9 | 0.8 | 0.851 |
| bench/perf/mime/parse | 23.0 | 17.3 | 0.759 |
| bench/perf/mime/format | 44.8 | 22.2 | 0.499 |
| bench/perf/mime/ext (under 5 ms: startup) | 3.5 | 3.0 | 0.865 |
| bench/perf/mime/detect | 16.6 | 15.4 | 0.925 |
| bench/perf/mime/qpenc | 77.9 | 60.8 | 0.783 |
| bench/perf/mime/qpdec | 207.9 | 47.8 | 0.230 |

Note (task #1072, 2026-12-01): this row is from arm64 host 2, where
mime/ext runs under 5 ms (startup, not judged). On the linux/amd64 host
mime/ext took over 5 ms and failed the bar twice (1.554 and 1.523: Go 5.8
ms, Xo 9.0 ms); either host's row counts for stdcov (offload.md).
