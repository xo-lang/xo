kind: scaling
module: sse
result: pass
commit: 966fb0507
source: bb63becd373f4db1ffbef7a9e4d998f8e913a64f162a82f14695775e3da3e4d1
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" sse
measure: 2 cases at n and 10n on arm64, best of 3, worst events; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/sse/scaling, each case's work timed at n and 10n.

- events: n=5000000 23.902ms 13 MB, 10n 232.947ms 49 MB: time 9.7x, peak memory 3.5x, guard test, pass
- one_event: n=10000000 10.993ms 29 MB, 10n 66.459ms 287 MB: time 6.0x, peak memory 9.7x, guard test, pass
