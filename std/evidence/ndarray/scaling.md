kind: scaling
module: ndarray
result: fail
commit: f1568a713
source: 72abc43ff69fbbe79b0c1b27162b35f08bcfdc80f551221df2a27b11e6570fd0
date: 2026-12-09
host: linux/arm64
command: go run ./scripts/stdproven scaling -host "linux/arm64" ndarray
measure: 3 cases at n and 10n on arm64, best of 3, worst sum; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/ndarray/scaling, each case's work timed at n and 10n.

- add: n=300000 2.095ms 26 MB, 10n 12.527ms 47 MB: time 6.0x, peak memory 1.8x, FAIL (the n run took 2.095ms, under 10ms (raise n))
- add_ip: n=1000000 11.617ms 26 MB, 10n 94.066ms 116 MB: time 8.1x, peak memory 4.5x, pass
- sum: n=1000000 4.239ms 26 MB, 10n 36.283ms 78 MB: time 8.6x, peak memory 3.0x, guard test, FAIL (the n run took 4.239ms, under 10ms (raise n))
