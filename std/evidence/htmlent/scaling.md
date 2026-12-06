kind: scaling
module: htmlent
result: pass
commit: 662b55b4d
source: 4f9a032d3b0a0ee5bf26a6615f0fe4876054f639cda3edb92e682393cb61a702
date: 2026-12-06
host: linux/arm64 host 4
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 4" htmlent
measure: 3 cases at n and 10n on arm64, best of 3, worst known; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/htmlent/scaling, each case's work timed at n and 10n.

- known: n=2000000 20.451ms 15 MB, 10n 206.851ms 15 MB: time 10.1x, peak memory 1.0x, guard test, pass
- unknown: n=2000000 36.749ms 15 MB, 10n 360.445ms 15 MB: time 9.8x, peak memory 1.0x, pass
- two_rune: n=2000000 37.463ms 15 MB, 10n 367.153ms 15 MB: time 9.8x, peak memory 1.0x, pass
