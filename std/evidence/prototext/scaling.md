kind: scaling
module: prototext
result: pass
commit: a977dbc47
source: d6d91f09c5442c3d906b325d53097cfea6c0591c0b2ca28bd1618af76c5214f9
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" prototext
measure: 2 cases at n and 10n on arm64, best of 3, worst unmarshal; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/prototext/scaling, each case's work timed at n and 10n.

- marshal: n=2000000 17.388ms 16 MB, 10n 154.769ms 120 MB: time 8.9x, peak memory 7.2x, guard test, pass
- unmarshal: n=2000000 26.384ms 23 MB, 10n 256.697ms 199 MB: time 9.7x, peak memory 8.5x, pass
