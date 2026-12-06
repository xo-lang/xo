kind: scaling
module: multipart
result: pass
commit: 75db0cccf
source: c95f17d4a98c20cb888ed72f92cd5e5cfc9d43b338544579e183e5e11570b055
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" multipart
measure: 3 cases at n and 10n on arm64, best of 3, worst many_parts; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/multipart/scaling, each case's work timed at n and 10n.

- many_parts: n=8000000 12.689ms 24 MB, 10n 137.216ms 220 MB: time 10.8x, peak memory 8.9x, guard test, pass
- one_part: n=16000000 15.91ms 37 MB, 10n 116.797ms 344 MB: time 7.3x, peak memory 9.2x, pass
- write: n=8000000 12.248ms 16 MB, 10n 102.805ms 129 MB: time 8.4x, peak memory 7.7x, pass
