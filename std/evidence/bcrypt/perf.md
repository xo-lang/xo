kind: perf
module: bcrypt
result: pass
commit: 520bc4cd4
source: 66953e545bf1dd60107816d13dd5b719d70811cbf31747cc45bd7a3920177223
date: 2026-12-08
host: linux/arm64 host 2
arch: linux/arm64
replaces: a row from linux/amd64 host, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/arm64 host 2" bcrypt
measure: 3 cases of 1 twin directories, worst Xo / Go 1.009 over the cases above 5 ms (Proven at or under 1.05), 1m52s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/bcrypt, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/bcrypt/none (under 5 ms: startup) | 0.5 | 0.4 | 0.774 |
| bench/perf/bcrypt/hash | 875.5 | 882.2 | 1.007 |
| bench/perf/bcrypt/compare | 875.8 | 882.2 | 1.009 |
