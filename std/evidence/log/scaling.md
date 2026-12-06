kind: scaling
module: log
result: pass
commit: 75db0cccf
source: 8c8d7b272dd3959b5f5154b3eb00b299479a1c49fd3931ddfd712955c0f7a0d9
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" log
measure: 3 cases at n and 10n on arm64, best of 3, worst json; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 5s

Scaling evidence (decision 0769): the program std/evidence/log/scaling, each case's work timed at n and 10n.

- text: n=4000000 33.653ms 13 MB, 10n 323.242ms 13 MB: time 9.6x, peak memory 1.0x, guard test, pass
- json: n=4000000 39.918ms 13 MB, 10n 402.104ms 13 MB: time 10.1x, peak memory 1.0x, pass
- many_fields: n=4000000 39.897ms 61 MB, 10n 394.617ms 487 MB: time 9.9x, peak memory 8.0x, pass
