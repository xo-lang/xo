kind: scaling
module: deque
result: pass
commit: 662b55b4d
source: f17015181d59f9bb234d9c0e9dbd788aaa75883cc549df60d555ea829cb6c49a
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" deque
measure: 3 cases at n and 10n on arm64, best of 3, worst wrap; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/deque/scaling, each case's work timed at n and 10n.

- queue: n=2100000 19.657ms 115 MB, 10n 178.061ms 1011 MB: time 9.1x, peak memory 8.8x, guard test, pass
- wrap: n=4000000 28.522ms 13 MB, 10n 288.569ms 13 MB: time 10.1x, peak memory 1.0x, pass
- front_get: n=2100000 17.978ms 115 MB, 10n 158.278ms 1011 MB: time 8.8x, peak memory 8.8x, pass
