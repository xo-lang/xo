kind: scaling
module: uniclass
result: pass
commit: a977dbc47
source: 69af33c298e32d953cfc9b5b2c755df4044c8dde1a24716c2addac84940410b6
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" uniclass
measure: 2 cases at n and 10n on arm64, best of 3, worst unknown; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 8s

Scaling evidence (decision 0769): the program std/evidence/uniclass/scaling, each case's work timed at n and 10n.

- known: n=2000000 74.061ms 15 MB, 10n 752.691ms 15 MB: time 10.2x, peak memory 1.0x, guard test, pass
- unknown: n=2000000 152.731ms 15 MB, 10n 1.553393s 15 MB: time 10.2x, peak memory 1.0x, pass
