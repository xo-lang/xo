kind: scaling
module: jwt
result: pass
commit: c6b7237ba
source: 8a290e166bd3916a4aad17f5f69e63b58222c9546b9bf4457ec49421b1885b28
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" jwt
measure: 3 cases at n and 10n on arm64, best of 3, worst many; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 5s

Scaling evidence (decision 0769): the program std/evidence/jwt/scaling, each case's work timed at n and 10n.

- sign_big: n=8000000 12.196ms 23 MB, 10n 106.141ms 283 MB: time 8.7x, peak memory 11.9x, pass
- verify_big: n=8000000 30.408ms 39 MB, 10n 280.092ms 359 MB: time 9.2x, peak memory 9.2x, guard test, pass
- many: n=40000 76.906ms 11 MB, 10n 748.798ms 11 MB: time 9.7x, peak memory 1.0x, pass
