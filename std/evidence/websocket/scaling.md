kind: scaling
module: websocket
result: pass
commit: a977dbc47
source: 1d310087b654af9e09d332126802f47934bbcb7499c974fb98ddbfd4ba9bdf84
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" websocket
measure: 2 cases at n and 10n on arm64, best of 3, worst many_messages; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 7s

Scaling evidence (decision 0769): the program std/evidence/websocket/scaling, each case's work timed at n and 10n.

- one_message: n=16000000 14.673ms 69 MB, 10n 106.368ms 647 MB: time 7.2x, peak memory 9.3x, guard test, pass
- many_messages: n=80000000 142.001ms 11 MB, 10n 1.396131s 11 MB: time 9.8x, peak memory 1.0x, pass
