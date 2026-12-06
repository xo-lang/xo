kind: scaling
module: term
result: pass
commit: f221cac6a
source: e0b07b1a47cddd494ac7685b743cfe9184d9bd336d7671f7f1d9945939f54619
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" term
measure: 3 cases at n and 10n on arm64, best of 3, worst type_at_start; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 6s

Scaling evidence (decision 0769): the program std/evidence/term/scaling, each case's work timed at n and 10n.

- type_line: n=2000000 52.687ms 13 MB, 10n 536.491ms 21 MB: time 10.2x, peak memory 1.6x, guard test, pass
- type_at_start: n=50000 65.474ms 13 MB, 10n 694.089ms 13 MB: time 10.6x, peak memory 1.0x, pass
- strip: n=2000000 23.558ms 13 MB, 10n 231.045ms 85 MB: time 9.8x, peak memory 6.3x, pass
