kind: scaling
module: testing
result: pass
commit: 5735bb610
source: 9aa8c03336b1e83385f1f36dcf87bb49998f4bf3ccbdde772a975faf5b96642e
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" testing
measure: 2 cases at n and 10n on arm64, best of 3, worst check_fs; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/testing/scaling, each case's work timed at n and 10n.

- nest: n=8000000 47.938ms 14 MB, 10n 93.334ms 116 MB: time 1.9x, peak memory 8.3x, guard test, pass
- check_fs: n=40000000 12.764ms 14 MB, 10n 145.391ms 14 MB: time 11.4x, peak memory 1.0x, pass
