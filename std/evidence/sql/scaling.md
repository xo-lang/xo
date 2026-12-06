kind: scaling
module: sql
result: pass
commit: ef8880e80
source: a8807c7c4c45aa20394eb1914cb72af3156db7e29993470b9a6ebe05beb8af7e
date: 2026-12-06
host: linux/arm64
command: go run ./scripts/stdproven scaling -host "linux/arm64" sql
measure: 8 cases at n and 10n on arm64, best of 3, worst memory_scan; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 15s

Scaling evidence (decision 0769): the program std/evidence/sql/scaling, each case's work timed at n and 10n.

- pg_rows: n=100000 34.255ms 24 MB, 10n 311.836ms 181 MB: time 9.1x, peak memory 7.3x, pass
- pg_wide_text: n=20000000 21.658ms 65 MB, 10n 186.383ms 609 MB: time 8.6x, peak memory 9.3x, pass
- pg_int_array: n=300000 33.775ms 16 MB, 10n 315.569ms 155 MB: time 9.3x, peak memory 9.6x, pass
- memory_insert: n=20000 24.722ms 13 MB, 10n 252.017ms 80 MB: time 10.2x, peak memory 5.9x, pass
- memory_scan: n=100000 27.209ms 44 MB, 10n 330.376ms 309 MB: time 12.1x, peak memory 6.9x, pass
- named_params: n=100000 16.438ms 13 MB, 10n 165.164ms 17 MB: time 10.0x, peak memory 1.3x, pass
- parse_numeric: n=100000 41.222ms 14 MB, 10n 403.578ms 104 MB: time 9.8x, peak memory 7.1x, guard test, pass
- parse_composite: n=300000 47.57ms 16 MB, 10n 425.396ms 130 MB: time 8.9x, peak memory 7.8x, pass
