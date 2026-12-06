kind: scaling
module: random
result: pass
commit: 2b21c7699
source: 15e5a4744726f53cd5b6ce3c16178cbb26dae015d854da9a77cd551d32d45cc0
date: 2026-12-06
host: linux/arm64
command: go run ./scripts/stdproven scaling -host "linux/arm64" random
measure: 3 cases at n and 10n on arm64, best of 3, worst shuffle; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 1m1s

Scaling evidence (decision 0769): the program std/evidence/random/scaling, each case's work timed at n and 10n.

- bytes: n=20000000 940.635ms 21 MB, 10n 9.608103s 193 MB: time 10.2x, peak memory 9.0x, pass
- shuffle: n=4000000 357.46ms 33 MB, 10n 4.851719s 307 MB: time 13.6x, peak memory 9.2x, guard test, pass
- ints: n=4000000 300.673ms 14 MB, 10n 3.100096s 14 MB: time 10.3x, peak memory 1.0x, pass
