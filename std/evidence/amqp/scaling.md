kind: scaling
module: amqp
result: pass
commit: a977dbc47
source: 52965ffd9413947cd7ed455f7b8705365aa26ac952b4c6d7ed4de73616786e61
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" amqp
measure: 2 cases at n and 10n on arm64, best of 3, worst stream; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/amqp/scaling, each case's work timed at n and 10n.

- stream: n=8000000 19.794ms 14 MB, 10n 193.72ms 77 MB: time 9.8x, peak memory 5.4x, guard test, pass
- encode: n=4000000 24.53ms 14 MB, 10n 230.961ms 39 MB: time 9.4x, peak memory 2.7x, pass
