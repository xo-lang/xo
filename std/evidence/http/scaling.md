kind: scaling
module: http
result: pass
commit: b5450ba45
source: 9a2183ce3bce95f5b2d9738cdad96d8b628a4ff95dbdc8e218b03b7c213ba089
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 2" http
measure: 2 cases at n and 10n on arm64, best of 3, worst fields; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/http/scaling, each case's work timed at n and 10n.

- body: n=4000000 22.423ms 24 MB, 10n 48.564ms 257 MB: time 2.2x, peak memory 10.5x, guard test, pass
- fields: n=80000 23.253ms 14 MB, 10n 147.25ms 14 MB: time 6.3x, peak memory 1.0x, pass
