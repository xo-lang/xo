kind: perf
module: cron
result: pass
commit: 31f6ed7cd
source: 0211be0df6d91f839e794cff669aecb02de1a1f0fd9fb44a90005cc8e82388be
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" cron
measure: 4 cases of 1 twin directories, worst Xo / Go 0.800 over the cases above 5 ms (Proven at or under 1.05), 26s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/cron, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/cron/none (under 5 ms: startup) | 1.5 | 1.2 | 0.791 |
| bench/perf/cron/every5 | 99.5 | 79.7 | 0.800 |
| bench/perf/cron/weekday_ny | 318.0 | 114.2 | 0.359 |
| bench/perf/cron/monthly_last (under 5 ms: startup) | 4.5 | 3.4 | 0.756 |
