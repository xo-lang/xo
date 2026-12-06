kind: scaling
module: embed
result: pass
commit: 7cda5cadf
source: 3ec0d771d0898c3d983b5e0502938acd5f5a71a55adfd5dff95e71ab245c88ed
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" embed
measure: 4 cases at n and 10n on arm64, best of 3, worst read; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 8s

Scaling evidence (decision 0769): the program std/evidence/embed/scaling, each case's work timed at n and 10n.

- read: n=200000 33.68ms 43 MB, 10n 484.048ms 357 MB: time 14.4x, peak memory 8.2x, guard test, pass
- paths: n=400000 73.062ms 89 MB, 10n 1.032195s 855 MB: time 14.1x, peak memory 9.6x, pass
- glob: n=100000 24.473ms 31 MB, 10n 240.681ms 231 MB: time 9.8x, peak memory 7.3x, pass
- read_dir: n=100000 33.569ms 35 MB, 10n 341.404ms 305 MB: time 10.2x, peak memory 8.5x, pass
