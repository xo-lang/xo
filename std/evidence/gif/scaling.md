kind: scaling
module: gif
result: pass
commit: 652d7d4ec
source: 24fa3b4a28a91ae9254e9b8e759deab5324e65981090305d7fef0cebdb889a5c
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" gif
measure: 3 cases at n and 10n on arm64, best of 3, worst decode_flat; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 7s

Scaling evidence (decision 0769): the program std/evidence/gif/scaling, each case's work timed at n and 10n.

- decode_noise: n=6000000 31.289ms 17 MB, 10n 291.632ms 187 MB: time 9.3x, peak memory 10.4x, pass
- decode_flat: n=8000000 27.237ms 16 MB, 10n 272.158ms 156 MB: time 10.0x, peak memory 9.3x, guard test, pass
- encode: n=2000000 27.84ms 13 MB, 10n 261.163ms 56 MB: time 9.4x, peak memory 4.1x, pass
