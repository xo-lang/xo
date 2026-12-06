kind: scaling
module: smtp
result: pass
commit: a977dbc47
source: 1470d51b000f7b96a222901c2fb01bd497d7f55b58353b8210f7a9d8982bfe26
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" smtp
measure: 2 cases at n and 10n on arm64, best of 3, worst many_rcpt; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/smtp/scaling, each case's work timed at n and 10n.

- big_message: n=8000000 10.856ms 18 MB, 10n 104.604ms 157 MB: time 9.6x, peak memory 8.5x, guard test, pass
- many_rcpt: n=200000 39.186ms 13 MB, 10n 385.88ms 13 MB: time 9.8x, peak memory 1.0x, pass
