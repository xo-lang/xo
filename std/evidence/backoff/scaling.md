kind: scaling
module: backoff
result: pass
commit: 662b55b4d
source: 1490673e0a86031367cf9238ee751597caa3c71eddfd9299619f037af8e7a787
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" backoff
measure: 3 cases at n and 10n on arm64, best of 3, worst delays; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 7s

Scaling evidence (decision 0769): the program std/evidence/backoff/scaling, each case's work timed at n and 10n.

- delays: n=2000000 55.794ms 13 MB, 10n 561.502ms 13 MB: time 10.1x, peak memory 1.0x, guard test, pass
- high_attempt: n=2000000 63.36ms 13 MB, 10n 636.553ms 13 MB: time 10.0x, peak memory 1.0x, pass
- no_jitter: n=2000000 51.259ms 13 MB, 10n 514.669ms 13 MB: time 10.0x, peak memory 1.0x, pass
