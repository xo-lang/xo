kind: scaling
module: grpchealth
result: pass
commit: a977dbc47
source: 2b4714bfd96dac707893abd0d971c9612d6e89eb3ae4de1940188366adeeb3d7
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" grpchealth
measure: 2 cases at n and 10n on arm64, best of 3, worst many_services; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/grpchealth/scaling, each case's work timed at n and 10n.

- many_services: n=400000 25.97ms 14 MB, 10n 287.674ms 58 MB: time 11.1x, peak memory 4.2x, guard test, pass
- one_service: n=2000000 54.155ms 14 MB, 10n 548.962ms 14 MB: time 10.1x, peak memory 1.0x, pass
