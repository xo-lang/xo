kind: scaling
module: crc64
result: pass
commit: 662b55b4d
source: 3bd2152457fa866fea42d7ce226f5e0ed10c3d399dff43376e90ef16b1c1f199
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" crc64
measure: 4 cases at n and 10n on arm64, best of 3, worst iso; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 5s

Scaling evidence (decision 0769): the program std/evidence/crc64/scaling, each case's work timed at n and 10n.

- iso: n=20000000 28.508ms 20 MB, 10n 291.939ms 191 MB: time 10.2x, peak memory 9.5x, pass
- ecma: n=20000000 28.375ms 20 MB, 10n 288.101ms 191 MB: time 10.2x, peak memory 9.5x, pass
- updates: n=1000000 25.462ms 12 MB, 10n 254.489ms 12 MB: time 10.0x, peak memory 1.0x, guard test, pass
- zeros: n=20000000 28.377ms 20 MB, 10n 288.966ms 191 MB: time 10.2x, peak memory 9.5x, pass
