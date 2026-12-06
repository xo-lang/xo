kind: scaling
module: jwt
result: pass
commit: 4aaf1ef62
source: ebebff563559de33c82c92ef44051e96a11bfd14aa1fa964759859a41ac58841
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 2" jwt
measure: 3 cases at n and 10n on arm64, best of 3, worst many; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 6s

Scaling evidence (decision 0769): the program std/evidence/jwt/scaling, each case's work timed at n and 10n.

- sign_big: n=8000000 17.994ms 21 MB, 10n 161.964ms 281 MB: time 9.0x, peak memory 13.0x, pass
- verify_big: n=8000000 39.751ms 36 MB, 10n 346.582ms 357 MB: time 8.7x, peak memory 9.7x, guard test, pass
- many: n=40000 68.513ms 9 MB, 10n 645.617ms 9 MB: time 9.4x, peak memory 1.0x, pass
