kind: scaling
module: xmlcodec
result: pass
commit: 259539298
source: c0e5f49d8e459b55f8a73b6dd97b64ecf4ac15482efa15641e64ced0457dcb0f
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" xmlcodec
measure: 2 cases at n and 10n on arm64, best of 3, worst parse_root; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/xmlcodec/scaling, each case's work timed at n and 10n.

- parse_root: n=2000000 24.727ms 44 MB, 10n 236.36ms 402 MB: time 9.6x, peak memory 9.1x, guard test, pass
- build: n=2000000 11.023ms 65 MB, 10n 87.289ms 602 MB: time 7.9x, peak memory 9.2x, pass
