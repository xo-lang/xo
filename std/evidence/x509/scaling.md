kind: scaling
module: x509
result: pass
commit: 82e686afb
source: d27a0cf09662ee17f00f4a9f467e630b6c7ef68f86d1efee7258de087fd42094
date: 2026-12-06
host: linux/arm64
command: go run ./scripts/stdproven scaling -host "linux/arm64" x509
measure: 2 cases at n and 10n on arm64, best of 3, worst der; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/x509/scaling, each case's work timed at n and 10n.

- pem: n=4000000 34.92ms 19 MB, 10n 333.908ms 159 MB: time 9.6x, peak memory 8.4x, guard test, pass
- der: n=4000000 38.055ms 19 MB, 10n 371.605ms 161 MB: time 9.8x, peak memory 8.3x, pass
