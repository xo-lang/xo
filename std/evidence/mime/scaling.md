kind: scaling
module: mime
result: pass
commit: fce3884ec
source: 219ff6b77a9887c21a3cf0f2e8a7ac3ed6bde71b24e7741ffabe43477b922b70
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" mime
measure: 2 cases at n and 10n on arm64, best of 3, worst format; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/mime/scaling, each case's work timed at n and 10n.

- parse: n=2000000 15.346ms 28 MB, 10n 145.303ms 238 MB: time 9.5x, peak memory 8.5x, guard test, pass
- format: n=2000000 20.153ms 25 MB, 10n 220.263ms 205 MB: time 10.9x, peak memory 8.2x, pass
