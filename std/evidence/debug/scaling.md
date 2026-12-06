kind: scaling
module: debug
result: pass
commit: 6a7111bde
source: 0763e797bc7e00aff8b029335ccc610a8d12474d7e40e02d175ac9c23084878e
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" debug
measure: 2 cases at n and 10n on arm64, best of 3, worst sched; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 10s

Scaling evidence (decision 0769): the program std/evidence/debug/scaling, each case's work timed at n and 10n.

- sched: n=40000000 176.31ms 13 MB, 10n 1.769787s 13 MB: time 10.0x, peak memory 1.0x, guard test, pass
- heap: n=40000000 38.909ms 255 MB, 10n 51.014ms 911 MB: time 1.3x, peak memory 3.6x, pass
