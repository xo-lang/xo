kind: scaling
module: trace
result: pass
commit: a977dbc47
source: c112c59366f659d8d7d5bd1b9f4cf004ad606af346bba77b029b5a682f873da2
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" trace
measure: 3 cases at n and 10n on arm64, best of 3, worst tracestate; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 18s

Scaling evidence (decision 0769): the program std/evidence/trace/scaling, each case's work timed at n and 10n.

- parse: n=400000 215.215ms 12 MB, 10n 2.095354s 12 MB: time 9.7x, peak memory 1.0x, guard test, pass
- format: n=1000000 99.576ms 12 MB, 10n 927.246ms 12 MB: time 9.3x, peak memory 1.0x, pass
- tracestate: n=100000 209.976ms 12 MB, 10n 2.067364s 12 MB: time 9.8x, peak memory 1.0x, pass
