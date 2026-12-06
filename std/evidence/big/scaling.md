kind: scaling
module: big
result: pass
commit: 3d6600b57
source: 53cce6ffc8581a160d0479668562224e3d483d1e090f787ba8b3914cfce99905
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" big
measure: 3 cases at n and 10n on arm64, best of 3, worst parse_hex; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/big/scaling, each case's work timed at n and 10n.

- add: n=16000000 14.253ms 12 MB, 10n 115.345ms 59 MB: time 8.1x, peak memory 4.6x, guard test, pass
- parse_hex: n=8000000 17.356ms 23 MB, 10n 154.212ms 229 MB: time 8.9x, peak memory 9.6x, pass
- text_hex: n=16000000 18.844ms 39 MB, 10n 166.01ms 382 MB: time 8.8x, peak memory 9.8x, pass
