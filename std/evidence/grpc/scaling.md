kind: scaling
module: grpc
result: pass
commit: 3d9c238c6
source: 58f2d59c10a77d27112bf4c6dd9d8928be37c998f16311016a3a47d1fb1dc00e
date: 2026-12-06
host: linux/arm64
command: go run ./scripts/stdproven scaling -host "linux/arm64" grpc
measure: 6 cases at n and 10n on arm64, best of 3, worst client_stream; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 8s

Scaling evidence (decision 0769): the program std/evidence/grpc/scaling, each case's work timed at n and 10n.

- unframe_many: n=1000000 23.195ms 12 MB, 10n 220.712ms 66 MB: time 9.5x, peak memory 5.5x, pass
- message_decode: n=2000000 15.039ms 12 MB, 10n 125.937ms 73 MB: time 8.4x, peak memory 6.1x, pass
- message_encode: n=2000000 53.865ms 12 MB, 10n 467.379ms 113 MB: time 8.7x, peak memory 9.2x, pass
- bin_decode: n=4000000 45.445ms 16 MB, 10n 360.656ms 145 MB: time 7.9x, peak memory 8.8x, pass
- client_stream: n=20000 17.021ms 12 MB, 10n 176.716ms 12 MB: time 10.4x, peak memory 1.0x, guard test, pass
- unary_big: n=32000000 10.65ms 163 MB, 10n 95.2ms 1540 MB: time 8.9x, peak memory 9.4x, guard test, pass
