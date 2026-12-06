kind: scaling
module: rate
result: pass
commit: 662b55b4d
source: eede7c3d501b5b87715b454ed321faf04dd5b4afd759c33507da498fbf2ebc01
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" rate
measure: 3 cases at n and 10n on arm64, best of 3, worst reserve; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 10s

Scaling evidence (decision 0769): the program std/evidence/rate/scaling, each case's work timed at n and 10n.

- allow_refused: n=2000000 108.879ms 13 MB, 10n 1.08217s 13 MB: time 9.9x, peak memory 1.0x, guard test, pass
- reserve: n=1000000 73.185ms 13 MB, 10n 735.672ms 13 MB: time 10.1x, peak memory 1.0x, pass
- allow_high: n=2000000 95.797ms 13 MB, 10n 962.228ms 13 MB: time 10.0x, peak memory 1.0x, pass
