kind: scaling
module: prelude
result: pass
commit: 6a7111bde
source: eb8d974c825de489ea42a66f14814dda7a123a61f761dd4f33e8fa5d219fc357
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" prelude
measure: 6 cases at n and 10n on arm64, best of 3, worst sort; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 21s

Scaling evidence (decision 0769): the program std/evidence/prelude/scaling, each case's work timed at n and 10n.

- sort: n=40000000 305.247ms 40 MB, 10n 3.461056s 383 MB: time 11.3x, peak memory 9.4x, pass
- map: n=400000 28.138ms 14 MB, 10n 303.703ms 53 MB: time 10.8x, peak memory 3.8x, pass
- split_join: n=40000000 62.609ms 184 MB, 10n 636.568ms 1827 MB: time 10.2x, peak memory 9.9x, pass
- replace: n=40000000 56.324ms 83 MB, 10n 557.054ms 827 MB: time 9.9x, peak memory 9.9x, pass
- build: n=40000000 44.571ms 31 MB, 10n 435.307ms 289 MB: time 9.8x, peak memory 9.2x, pass
- find_near: n=40000000 19.179ms 39 MB, 10n 192.585ms 382 MB: time 10.0x, peak memory 9.8x, guard test, pass
