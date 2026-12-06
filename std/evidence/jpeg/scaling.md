kind: scaling
module: jpeg
result: pass
commit: 259539298
source: 0cc5d054d0edecdbdd5e928380ef717cc78ca5df895fabddc18ae4fa34092f39
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" jpeg
measure: 2 cases at n and 10n on arm64, best of 3, worst decode; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/jpeg/scaling, each case's work timed at n and 10n.

- decode: n=8000000 24.492ms 16 MB, 10n 229.126ms 175 MB: time 9.4x, peak memory 10.6x, guard test, pass
- encode: n=4000000 21.827ms 13 MB, 10n 190.243ms 78 MB: time 8.7x, peak memory 5.7x, pass
