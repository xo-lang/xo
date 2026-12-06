kind: scaling
module: fnv
result: pass
commit: 38e99db40
source: 5f34cd0ac2005b37cf77ebf324b2f8d539b5827efe52c87aebbb39fc17218cba
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" fnv
measure: 4 cases at n and 10n on arm64, best of 3, worst sum64; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/fnv/scaling, each case's work timed at n and 10n.

- sum32a: n=20000000 19.247ms 19 MB, 10n 195.808ms 191 MB: time 10.2x, peak memory 9.6x, pass
- sum64: n=20000000 19.143ms 19 MB, 10n 196.746ms 191 MB: time 10.3x, peak memory 9.6x, pass
- sum128a: n=4000000 16.115ms 14 MB, 10n 163.389ms 39 MB: time 10.1x, peak memory 2.7x, pass
- updates: n=1000000 15.653ms 14 MB, 10n 157.755ms 14 MB: time 10.1x, peak memory 1.0x, guard test, pass
