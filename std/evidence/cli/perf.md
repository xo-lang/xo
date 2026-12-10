kind: perf
module: cli
result: pass
commit: fabc2c0b6
source: b661890cf975769c618b42afafe8010b707260ab73a8a0dd931db0ff7d8aef37
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" cli
measure: 2 cases of 1 twin directories, worst Xo / Go 0.792 over the cases above 5 ms (Proven at or under 1.05), 13s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/cli, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/cli/none (under 5 ms: startup) | 1.5 | 1.2 | 0.809 |
| bench/perf/cli/parse | 157.4 | 123.7 | 0.792 |
