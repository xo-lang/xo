kind: perf
module: yaml
result: pass
commit: 4bbdcf201
source: 49259837f6e3a9389403b7505ee374cb391f93cf7ec935f5ea6a384dba690c1a
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" yaml
measure: 4 cases of 1 twin directories, worst Xo / Go 1.015 over the cases above 5 ms (Proven at or under 1.05), 2m1s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/yamlderive, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/yamlderive/parse | 761.4 | 772.4 | 1.015 |
| bench/perf/yamlderive/decode | 820.9 | 757.0 | 0.920 |
| bench/perf/yamlderive/encode | 407.2 | 218.7 | 0.538 |
| bench/perf/yamlderive/none (under 5 ms: startup) | 1.7 | 1.2 | 0.732 |
