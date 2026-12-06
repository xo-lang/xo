kind: scaling
module: template
result: pass
commit: a4703b7de
source: 45ce4b9012940d1bc684fc2e6f85e581eca380de7a2dda0663532118b0ae27f5
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" template
measure: 3 cases at n and 10n on arm64, best of 3, worst many_actions; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/template/scaling, each case's work timed at n and 10n.

- range: n=2000000 38.721ms 99 MB, 10n 357.384ms 892 MB: time 9.2x, peak memory 9.0x, guard test, pass
- many_actions: n=1000000 39.965ms 78 MB, 10n 397.973ms 751 MB: time 10.0x, peak memory 9.5x, pass
- big_value: n=8000000 11.73ms 32 MB, 10n 81.521ms 308 MB: time 7.0x, peak memory 9.5x, pass
