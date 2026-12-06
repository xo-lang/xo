kind: scaling
module: adler32
result: pass
commit: 662b55b4d
source: 3404e8e15f502d2d00e20369198cc5818488606ad73071f781b925f39c579f9e
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" adler32
measure: 3 cases at n and 10n on arm64, best of 3, worst updates; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/adler32/scaling, each case's work timed at n and 10n.

- whole: n=20000000 21.75ms 20 MB, 10n 215.95ms 191 MB: time 9.9x, peak memory 9.6x, pass
- updates: n=1000000 22.903ms 11 MB, 10n 231.926ms 11 MB: time 10.1x, peak memory 1.0x, guard test, pass
- zeros: n=20000000 21.489ms 20 MB, 10n 217.056ms 191 MB: time 10.1x, peak memory 9.6x, pass
