kind: perf
module: smtp
result: pass
commit: 31f6ed7cd
source: d1c6c14d0c1dbb1742b63e39b4019fe771572dfa37a9034387be38592e000053
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" smtp
measure: 2 cases of 1 twin directories, worst Xo / Go 0.990 over the cases above 5 ms (Proven at or under 1.05), 49s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/smtp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/smtp/none (under 5 ms: startup) | 2.1 | 1.2 | 0.574 |
| bench/perf/smtp/send | 682.5 | 672.2 | 0.990 |
