kind: scaling
module: heap
result: pass
commit: bf62ba869
source: e168e8eed85b199d9a02ee6d0c6f1982fb69cc99d3569c5740a630a5882a0cf0
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" heap
measure: 3 cases at n and 10n on arm64, best of 3, worst descending; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 14s

Scaling evidence (decision 0769): the program std/evidence/heap/scaling, each case's work timed at n and 10n.

- push_pop: n=2000000 171.296ms 12 MB, 10n 1.715437s 12 MB: time 10.0x, peak memory 1.0x, guard test, pass
- descending: n=1000000 185.147ms 12 MB, 10n 2.156011s 78 MB: time 11.6x, peak memory 6.2x, pass
- equal: n=1000000 11.912ms 12 MB, 10n 113.818ms 78 MB: time 9.6x, peak memory 6.2x, pass
