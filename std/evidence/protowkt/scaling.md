kind: scaling
module: protowkt
result: pass
commit: 60d3b127f
source: 63e107aab3666403a7a0c58e47c08138c819e660fabc1faba01a648b6472ee59
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" protowkt
measure: 3 cases at n and 10n on arm64, best of 3, worst timestamps; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/protowkt/scaling, each case's work timed at n and 10n.

- decode_list: n=4000000 18.643ms 58 MB, 10n 177.491ms 543 MB: time 9.5x, peak memory 9.3x, guard test, pass
- encode_list: n=4000000 13.149ms 35 MB, 10n 116.75ms 329 MB: time 8.9x, peak memory 9.3x, pass
- timestamps: n=1000000 24.21ms 13 MB, 10n 237.279ms 13 MB: time 9.8x, peak memory 1.0x, pass
