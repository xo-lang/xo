kind: scaling
module: bcrypt
result: pass
commit: deb8d5032
source: 66953e545bf1dd60107816d13dd5b719d70811cbf31747cc45bd7a3920177223
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" bcrypt
measure: 2 cases at n and 10n on arm64, best of 3, worst compares; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/bcrypt/scaling, each case's work timed at n and 10n.

- hashes: n=20 16.974ms 11 MB, 10n 161.489ms 11 MB: time 9.5x, peak memory 1.0x, guard test, pass
- compares: n=20 16.77ms 11 MB, 10n 160.259ms 11 MB: time 9.6x, peak memory 1.0x, pass
