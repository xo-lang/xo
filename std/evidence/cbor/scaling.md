kind: scaling
module: cbor
result: pass
commit: 393e88930
source: 6702a0578729ff35020068fdee0eac8c79b6ed2dc3d4c3c58c68399376ff7b2f
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" cbor
measure: 3 cases at n and 10n on arm64, best of 3, worst map; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 5s

Scaling evidence (decision 0769): the program std/evidence/cbor/scaling, each case's work timed at n and 10n.

- array: n=8000000 24.049ms 41 MB, 10n 229.939ms 382 MB: time 9.6x, peak memory 9.2x, guard test, pass
- map: n=8000000 12.323ms 62 MB, 10n 119.242ms 624 MB: time 9.7x, peak memory 10.1x, pass
- encode: n=4000000 23.387ms 28 MB, 10n 209.996ms 224 MB: time 9.0x, peak memory 7.8x, pass
