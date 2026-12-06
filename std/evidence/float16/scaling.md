kind: scaling
module: float16
result: pass
commit: f221cac6a
source: e404dad83b3ff566c944b9e8e11289f4fb23936843e07453c7efe29a7ddebf2b
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" float16
measure: 4 cases at n and 10n on arm64, best of 3, worst half_values; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/float16/scaling, each case's work timed at n and 10n.

- half_list: n=4000000 17.062ms 24 MB, 10n 155.761ms 230 MB: time 9.1x, peak memory 9.3x, guard test, pass
- bf16_list: n=4000000 15.457ms 24 MB, 10n 132.513ms 230 MB: time 8.6x, peak memory 9.3x, pass
- half_values: n=4000000 12.709ms 24 MB, 10n 139.812ms 231 MB: time 11.0x, peak memory 9.4x, pass
- one_at_a_time: n=4000000 24.776ms 13 MB, 10n 239.531ms 13 MB: time 9.7x, peak memory 1.0x, pass
