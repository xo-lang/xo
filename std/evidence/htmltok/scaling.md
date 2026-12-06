kind: scaling
module: htmltok
result: pass
commit: 393e88930
source: 77e6acbc9c11dd1b8587d9c9156b904db0539a8bc4c73ed4848124c86f6f9754
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" htmltok
measure: 3 cases at n and 10n on arm64, best of 3, worst tags; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 5s

Scaling evidence (decision 0769): the program std/evidence/htmltok/scaling, each case's work timed at n and 10n.

- tags: n=4000000 50.1ms 13 MB, 10n 508.388ms 39 MB: time 10.1x, peak memory 2.8x, guard test, pass
- entities: n=4000000 15.264ms 13 MB, 10n 148.846ms 59 MB: time 9.8x, peak memory 4.3x, pass
- comment: n=8000000 45.136ms 13 MB, 10n 451.092ms 77 MB: time 10.0x, peak memory 5.6x, pass
