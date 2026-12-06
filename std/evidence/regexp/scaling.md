kind: scaling
module: regexp
result: pass
commit: a4703b7de
source: 745fbd2243ad8133cdf2492e91e9a5bd72c0597031980bf4117b135fa7ff5a0d
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" regexp
measure: 3 cases at n and 10n on arm64, best of 3, worst replace; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 9s

Scaling evidence (decision 0769): the program std/evidence/regexp/scaling, each case's work timed at n and 10n.

- find_all: n=2000000 105.287ms 31 MB, 10n 1.0417s 271 MB: time 9.9x, peak memory 8.7x, pass
- nested_plus: n=400000 43.424ms 13 MB, 10n 432.176ms 13 MB: time 10.0x, peak memory 1.0x, guard test, pass
- replace: n=1000000 79.206ms 13 MB, 10n 789.944ms 21 MB: time 10.0x, peak memory 1.6x, pass
