kind: scaling
module: sql
result: pass
commit: 92f099e32
source: b7f829230401f6a50401388ec5ea0ea22b8858c9e0fc085b2f7428b8da23fa1b
date: 2026-11-24
host: linux/arm64
command: go run ./scripts/stdproven scaling -host "linux/arm64" sql
measure: 8 cases at n and 10n on arm64, best of 3, worst pg_rows; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 20s

Scaling evidence (decision 0769): the program std/evidence/sql/scaling, each case's work timed at n and 10n.

- pg_rows: n=100000 35.675ms 32 MB, 10n 524.988ms 252 MB: time 14.7x, peak memory 7.7x, pass
- pg_wide_text: n=20000000 43.338ms 99 MB, 10n 320.72ms 911 MB: time 7.4x, peak memory 9.1x, pass
- pg_int_array: n=300000 28.706ms 18 MB, 10n 375.416ms 159 MB: time 13.1x, peak memory 8.6x, pass
- memory_insert: n=20000 25.483ms 15 MB, 10n 311.507ms 75 MB: time 12.2x, peak memory 5.0x, pass
- memory_scan: n=100000 34.631ms 41 MB, 10n 373.545ms 302 MB: time 10.8x, peak memory 7.2x, pass
- named_params: n=100000 14.408ms 15 MB, 10n 161.492ms 22 MB: time 11.2x, peak memory 1.5x, pass
- parse_numeric: n=100000 35.876ms 15 MB, 10n 352.589ms 111 MB: time 9.8x, peak memory 7.5x, guard test, pass
- parse_composite: n=300000 39.869ms 19 MB, 10n 507.73ms 153 MB: time 12.7x, peak memory 7.9x, pass
