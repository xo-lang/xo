kind: scaling
module: protowire
result: pass
commit: a977dbc47
source: 5ffa9b747f727890d7aa9487f52e97351ddaa75fa2423099a2e9238f9d494eef
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" protowire
measure: 3 cases at n and 10n on arm64, best of 3, worst varints; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/protowire/scaling, each case's work timed at n and 10n.

- varints: n=8000000 25.748ms 152 MB, 10n 251.921ms 1502 MB: time 9.8x, peak memory 9.9x, guard test, pass
- bytes_fields: n=8000000 21.155ms 32 MB, 10n 194.599ms 317 MB: time 9.2x, peak memory 9.6x, pass
- walk: n=4000000 23.467ms 19 MB, 10n 176.464ms 159 MB: time 7.5x, peak memory 8.3x, pass
