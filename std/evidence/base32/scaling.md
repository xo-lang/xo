kind: scaling
module: base32
result: pass
commit: 662b55b4d
source: ef021aa0b7f5a9e61c1bdfeb381377f55fd505f8434b66e4357ce139689c7224
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" base32
measure: 4 cases at n and 10n on arm64, best of 3, worst decode; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/base32/scaling, each case's work timed at n and 10n.

- encode: n=5000000 23.787ms 13 MB, 10n 211.539ms 125 MB: time 8.9x, peak memory 9.3x, pass
- decode: n=5000000 23.176ms 13 MB, 10n 226.218ms 125 MB: time 9.8x, peak memory 9.3x, pass
- one_letter: n=8000000 23.303ms 13 MB, 10n 225.616ms 125 MB: time 9.7x, peak memory 9.3x, guard test, pass
- hex_nopad: n=5000000 17.364ms 13 MB, 10n 169.011ms 125 MB: time 9.7x, peak memory 9.3x, pass
