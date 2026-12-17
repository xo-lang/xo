kind: perf
module: mail
result: pass
commit: 31f6ed7cd
source: 5b7650e8fbe37182e12adcde5852d27bdfa8e8b9b4552e6f71b83304e5aec9c0
date: 2026-12-10
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" mail
measure: 6 cases of 1 twin directories, worst Xo / Go 0.940 over the cases above 5 ms (Proven at or under 1.05), 27s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/mail, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/mail/none (under 5 ms: startup) | 2.1 | 1.8 | 0.901 |
| bench/perf/mail/addr | 44.3 | 24.3 | 0.547 |
| bench/perf/mail/list | 126.5 | 58.7 | 0.470 |
| bench/perf/mail/display | 15.6 | 14.4 | 0.940 |
| bench/perf/mail/msg | 211.5 | 43.4 | 0.205 |
| bench/perf/mail/date | 150.2 | 27.6 | 0.185 |
