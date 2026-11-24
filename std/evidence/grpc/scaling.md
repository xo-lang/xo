kind: scaling
module: grpc
result: pass
commit: da82a44e7
source: f0a94496751991c4cf187cb33ae2ebce8d2a2c622e37e8aa7397410af35d4bf6
date: 2026-11-24
host: darwin/arm64
command: go run ./scripts/stdproven scaling -host "darwin/arm64" grpc
measure: 6 cases at n and 10n on arm64, best of 3, worst message_encode; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 5s

Scaling evidence (decision 0769): the program std/evidence/grpc/scaling, each case's work timed at n and 10n.

- unframe_many: n=1000000 17.362ms 9 MB, 10n 161.901ms 67 MB: time 9.3x, peak memory 7.0x, pass
- message_decode: n=2000000 12.048ms 10 MB, 10n 105.427ms 74 MB: time 8.8x, peak memory 7.2x, pass
- message_encode: n=2000000 44.708ms 12 MB, 10n 431.927ms 132 MB: time 9.7x, peak memory 10.7x, pass
- bin_decode: n=4000000 34.775ms 17 MB, 10n 325.074ms 146 MB: time 9.3x, peak memory 8.3x, pass
- client_stream: n=20000 12.797ms 7 MB, 10n 100.752ms 18 MB: time 7.9x, peak memory 2.3x, guard test, pass
- unary_big: n=24000000 13.09ms 134 MB, 10n 88.019ms 1168 MB: time 6.7x, peak memory 8.7x, guard test, pass
