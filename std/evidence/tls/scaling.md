kind: scaling
module: tls
result: pass
commit: 4aaf1ef62
source: d364156f7d65ac3ce2b62578e851278ddde2d717881791c79d5be6e055ef1111
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 2" tls
measure: 3 cases at n and 10n on arm64, best of 3, worst bulk13; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/tls/scaling, each case's work timed at n and 10n.

- bulk13: n=40000000 20.45ms 10 MB, 10n 204.244ms 10 MB: time 10.0x, peak memory 1.0x, guard test, pass
- bulk12: n=40000000 25.205ms 10 MB, 10n 176.837ms 10 MB: time 7.0x, peak memory 1.0x, pass
- handshakes: n=8000000 14.924ms 10 MB, 10n 136.761ms 10 MB: time 9.2x, peak memory 1.0x, pass
