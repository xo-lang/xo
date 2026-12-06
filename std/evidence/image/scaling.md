kind: scaling
module: image
result: pass
commit: a977dbc47
source: 73a3bacf07e6417fb98431a9fcf6999c4b3436a6f53ffb13b636304c1e519c8b
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" image
measure: 2 cases at n and 10n on arm64, best of 3, worst scale; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/image/scaling, each case's work timed at n and 10n.

- draw_over: n=8000000 17.397ms 23 MB, 10n 145.989ms 229 MB: time 8.4x, peak memory 9.6x, guard test, pass
- scale: n=4000000 42.293ms 23 MB, 10n 457.242ms 213 MB: time 10.8x, peak memory 9.1x, pass
