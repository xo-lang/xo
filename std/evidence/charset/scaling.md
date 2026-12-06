kind: scaling
module: charset
result: pass
commit: 6e37788fd
source: 4d2081ffec2411695149d5f663c86a74cf384004e18f6de3e1e716dc8c85257e
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" charset
measure: 4 cases at n and 10n on arm64, best of 3, worst cp1252; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 5s

Scaling evidence (decision 0769): the program std/evidence/charset/scaling, each case's work timed at n and 10n.

- cp1252: n=8000000 15.782ms 17 MB, 10n 156.189ms 147 MB: time 9.9x, peak memory 8.4x, guard test, pass
- sjis: n=4000000 13.977ms 11 MB, 10n 138.23ms 67 MB: time 9.9x, peak memory 5.7x, pass
- gb18030: n=4000000 16.263ms 11 MB, 10n 159.431ms 67 MB: time 9.8x, peak memory 5.7x, pass
- encode_sjis: n=2000000 12.215ms 11 MB, 10n 116.605ms 35 MB: time 9.5x, peak memory 3.0x, pass
