kind: perf
module: template
result: pass
commit: 31f6ed7cd
source: 7390a82b682cc04c17539935879f18cccb7ba070d0cba3c39e3fdc2883aceee6
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" template
measure: 3 cases of 1 twin directories, worst Xo / Go 0.558 over the cases above 5 ms (Proven at or under 1.05), 26s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/template, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/template/none (under 5 ms: startup) | 1.7 | 1.3 | 0.781 |
| bench/perf/template/parse | 165.9 | 71.1 | 0.428 |
| bench/perf/template/render | 268.7 | 150.2 | 0.558 |
