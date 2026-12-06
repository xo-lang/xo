kind: scaling
module: ui
result: pass
commit: 6a7111bde
source: 5bf7331ef42b0ebae40ca718e78cf515eedd6aeb285aa5ff0d5f1dc41219b4a5
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" ui
measure: 3 cases at n and 10n on arm64, best of 3, worst render_deep; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/ui/scaling, each case's work timed at n and 10n.

- render_wide: n=4000000 23.215ms 61 MB, 10n 205.191ms 579 MB: time 8.8x, peak memory 9.4x, guard test, pass
- render_deep: n=4000000 18.787ms 13 MB, 10n 186.962ms 26 MB: time 10.0x, peak memory 2.0x, pass
- room_delta: n=4000000 11.898ms 13 MB, 10n 114.244ms 118 MB: time 9.6x, peak memory 8.7x, pass
