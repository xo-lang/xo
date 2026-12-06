kind: scaling
module: time
result: pass
commit: f91c0035c
source: 8d4e5b742e506c7622ca1f3b41b3b10d12dfa3920b1873345eff2b46ff9b3018
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" time
measure: 2 cases at n and 10n on arm64, best of 3, worst parse; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/time/scaling, each case's work timed at n and 10n.

- format: n=8000000 19.976ms 13 MB, 10n 195.819ms 13 MB: time 9.8x, peak memory 1.0x, guard test, pass
- parse: n=8000000 64.181ms 13 MB, 10n 646.405ms 13 MB: time 10.1x, peak memory 1.0x, pass
