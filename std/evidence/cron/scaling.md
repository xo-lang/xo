kind: scaling
module: cron
result: pass
commit: 393e88930
source: 450a383be1c57801b9ae6b08cdbffae6682f9ff0fe6ede6f56af65b529443b92
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" cron
measure: 3 cases at n and 10n on arm64, best of 3, worst parses; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 13s

Scaling evidence (decision 0769): the program std/evidence/cron/scaling, each case's work timed at n and 10n.

- next_chain: n=400000 101.608ms 12 MB, 10n 1.016241s 12 MB: time 10.0x, peak memory 1.0x, guard test, pass
- leap_day: n=40000 118.309ms 12 MB, 10n 1.182408s 12 MB: time 10.0x, peak memory 1.0x, pass
- parses: n=200000 156.661ms 12 MB, 10n 1.568617s 12 MB: time 10.0x, peak memory 1.0x, pass
