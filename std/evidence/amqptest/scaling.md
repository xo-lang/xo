kind: scaling
module: amqptest
result: pass
commit: 649264a28
source: 671d796c8a6c622bcadba474ece0573cfce9e2775f1041d45ac474c39a209ff9
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" amqptest
measure: 2 cases at n and 10n on arm64, best of 3, worst put_ready; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 6s

Scaling evidence (decision 0769): the program std/evidence/amqptest/scaling, each case's work timed at n and 10n.

- put_ready: n=4000000 18.685ms 51 MB, 10n 175.773ms 474 MB: time 9.4x, peak memory 9.1x, pass
- deep_queue: n=4000000 74.185ms 13 MB, 10n 689.484ms 54 MB: time 9.3x, peak memory 3.9x, guard test, pass
