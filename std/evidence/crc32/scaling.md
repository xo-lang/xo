kind: scaling
module: crc32
result: pass
commit: 393e88930
source: c28ffd513c98b7fc8870b3c125dda16aa15abee4a13b6638cf9d7d29be1218fc
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" crc32
measure: 3 cases at n and 10n on arm64, best of 3, worst castagnoli; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/crc32/scaling, each case's work timed at n and 10n.

- ieee: n=8000000 45.665ms 12 MB, 10n 458.849ms 77 MB: time 10.0x, peak memory 6.1x, pass
- castagnoli: n=8000000 27.643ms 12 MB, 10n 287.012ms 77 MB: time 10.4x, peak memory 6.1x, pass
- updates: n=6000000 13.732ms 12 MB, 10n 136.524ms 12 MB: time 9.9x, peak memory 1.0x, guard test, pass
