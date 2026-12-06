kind: scaling
module: proctree
result: pass
commit: 594235348
source: 3d331e41d79645336bf604dfcb14f97948bc5a63aac6575949444e07b702c59d
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" proctree
measure: 3 cases at n and 10n on arm64, best of 3, worst kill; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/proctree/scaling, each case's work timed at n and 10n.

- pids: n=4000000 21.659ms 11 MB, 10n 119.934ms 11 MB: time 5.5x, peak memory 1.0x, pass
- descendants: n=4000000 16.457ms 11 MB, 10n 87.353ms 11 MB: time 5.3x, peak memory 1.0x, pass
- kill: n=4000000 18.21ms 11 MB, 10n 176.463ms 11 MB: time 9.7x, peak memory 1.0x, guard test, pass
