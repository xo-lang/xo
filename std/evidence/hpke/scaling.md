kind: scaling
module: hpke
result: pass
commit: 60d3b127f
source: fe5b18835b7ceb5cb22da5471136f8d9ffeb59dc0fee432b71aeb9131c78478c
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" hpke
measure: 2 cases at n and 10n on arm64, best of 3, worst many_messages; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/hpke/scaling, each case's work timed at n and 10n.

- one_message: n=16000000 16.936ms 47 MB, 10n 120.395ms 459 MB: time 7.1x, peak memory 9.7x, guard test, pass
- many_messages: n=80000000 20.891ms 12 MB, 10n 206.028ms 12 MB: time 9.9x, peak memory 1.0x, pass
