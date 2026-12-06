kind: scaling
module: uuid
result: pass
commit: f6fbe419b
source: 6988fbe0a9330cf2be5d71b25ade0f6d7bed902cedbf29fa6dda5ca358b89366
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" uuid
measure: 2 cases at n and 10n on arm64, best of 3, worst parse; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/uuid/scaling, each case's work timed at n and 10n.

- parse: n=8000000 18.381ms 11 MB, 10n 197.112ms 11 MB: time 10.7x, peak memory 1.0x, guard test, pass
- display: n=8000000 15.118ms 11 MB, 10n 149.97ms 11 MB: time 9.9x, peak memory 1.0x, pass
