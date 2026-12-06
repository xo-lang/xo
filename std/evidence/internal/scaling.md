kind: scaling
module: internal
result: pass
commit: fce3884ec
source: f3512856c00f75bc92931e1dcceab7aa69aba70747098baeceefd5e53dcd95c0
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" internal
measure: 4 cases at n and 10n on arm64, best of 3, worst dir_names; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 8s

Scaling evidence (decision 0769): the program std/evidence/internal/scaling, each case's work timed at n and 10n.

- compress_text: n=40000000 20.97ms 41 MB, 10n 211.309ms 384 MB: time 10.1x, peak memory 9.3x, guard test, pass
- compress_random: n=40000000 11.596ms 77 MB, 10n 103.303ms 765 MB: time 8.9x, peak memory 9.8x, pass
- decompress: n=40000000 24.341ms 79 MB, 10n 243.029ms 766 MB: time 10.0x, peak memory 9.6x, pass
- dir_names: n=200000000 13.953ms 11 MB, 10n 156.269ms 11 MB: time 11.2x, peak memory 1.0x, pass
