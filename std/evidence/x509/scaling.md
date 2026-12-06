kind: scaling
module: x509
result: pass
commit: 75db0cccf
source: 1f7110e2ed206e4ca2b1da409c351ce8efd8533b8d7ca1541a968e06f7e3f767
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" x509
measure: 2 cases at n and 10n on arm64, best of 3, worst der; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/x509/scaling, each case's work timed at n and 10n.

- pem: n=4000000 38.573ms 19 MB, 10n 382.014ms 159 MB: time 9.9x, peak memory 8.4x, guard test, pass
- der: n=4000000 41.986ms 19 MB, 10n 416.946ms 161 MB: time 9.9x, peak memory 8.3x, pass
