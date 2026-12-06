kind: scaling
module: task
result: pass
commit: 662b55b4d
source: 6babe2f4890c18809ac9e94e695cd3453f0b035eb26e4974a8250c2adddfec9e
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" task
measure: 3 cases at n and 10n on arm64, best of 3, worst map_concurrent; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/task/scaling, each case's work timed at n and 10n.

- map_concurrent: n=200000 26.392ms 31 MB, 10n 315.449ms 184 MB: time 12.0x, peak memory 5.8x, guard test, pass
- map_serial: n=200000 21.734ms 19 MB, 10n 169.588ms 173 MB: time 7.8x, peak memory 8.9x, pass
- semaphore: n=2000000 13.065ms 11 MB, 10n 131.981ms 11 MB: time 10.1x, peak memory 1.0x, pass
