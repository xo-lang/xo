kind: scaling
module: protobuf
result: pass
commit: c9704815e
source: 60304805bf37b3c5deea63383cba965beb1f1a614dd538624505c54449ececc3
date: 2026-11-24
host: darwin/arm64
command: go run ./scripts/stdproven scaling -host "darwin/arm64" protobuf
measure: 8 cases at n and 10n on arm64, best of 3, worst big_string; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 10s

Scaling evidence (decision 0769): the program std/evidence/protobuf/scaling, each case's work timed at n and 10n.

- packed_decode: n=4000000 15.107ms 47 MB, 10n 127.008ms 524 MB: time 8.4x, peak memory 11.1x, pass
- repeated_str: n=1500000 14.332ms 45 MB, 10n 147.412ms 549 MB: time 10.3x, peak memory 12.0x, pass
- unknown_keep: n=1500000 15.464ms 15 MB, 10n 157.083ms 209 MB: time 10.2x, peak memory 13.4x, guard test, pass
- scalar_last_wins: n=3000000 15.374ms 15 MB, 10n 160.439ms 143 MB: time 10.4x, peak memory 9.5x, pass
- message_merge: n=1000000 18.803ms 18 MB, 10n 168.784ms 165 MB: time 9.0x, peak memory 9.1x, pass
- big_string: n=20000000 10.532ms 41 MB, 10n 120.612ms 384 MB: time 11.5x, peak memory 9.3x, pass
- marshal_packed: n=3000000 13.496ms 42 MB, 10n 122.084ms 394 MB: time 9.0x, peak memory 9.2x, pass
- read_varints: n=3000000 10.414ms 11 MB, 10n 93.993ms 84 MB: time 9.0x, peak memory 7.6x, pass
