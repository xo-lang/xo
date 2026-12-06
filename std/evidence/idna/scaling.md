kind: scaling
module: idna
result: pass
commit: 662b55b4d
source: 43b4baadf7fdc861b507d754c17e8964dbf7cf90ebef483c2d75810202155e30
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" idna
measure: 3 cases at n and 10n on arm64, best of 3, worst long_label; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/idna/scaling, each case's work timed at n and 10n.

- labels: n=600000 16.275ms 12 MB, 10n 165.028ms 18 MB: time 10.1x, peak memory 1.5x, guard test, pass
- puny_labels: n=50000 19.903ms 12 MB, 10n 183.411ms 51 MB: time 9.2x, peak memory 4.3x, pass
- long_label: n=20000 26.601ms 12 MB, 10n 341.138ms 12 MB: time 12.8x, peak memory 1.0x, pass
