kind: scaling
module: grpcreflect
result: pass
commit: e31e44f5f
source: 783ada31540d1c73be6dc6009f7b9ec87b8c46374eed57c6000a235b99dc2a85
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" grpcreflect
measure: 3 cases at n and 10n on arm64, best of 3, worst services; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/grpcreflect/scaling, each case's work timed at n and 10n.

- files: n=4000000 19.299ms 13 MB, 10n 127.976ms 80 MB: time 6.6x, peak memory 5.9x, guard test, pass
- services: n=4000000 11.601ms 33 MB, 10n 138.929ms 296 MB: time 12.0x, peak memory 8.9x, pass
- encode: n=4000000 12.283ms 13 MB, 10n 53.095ms 80 MB: time 4.3x, peak memory 5.9x, pass
