kind: scaling
module: metrics
result: pass
commit: deb8d5032
source: b03345c1ec186e9cb9f129ad7f24049137ebc265ab6d75e21799bc34c078d88a
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" metrics
measure: 3 cases at n and 10n on arm64, best of 3, worst counters; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 8s

Scaling evidence (decision 0769): the program std/evidence/metrics/scaling, each case's work timed at n and 10n.

- counters: n=4000000 113.933ms 219 MB, 10n 1.167351s 2130 MB: time 10.2x, peak memory 9.7x, guard test, pass
- label_values: n=4000000 16.887ms 12 MB, 10n 117.441ms 12 MB: time 7.0x, peak memory 1.0x, pass
- incs: n=2000000 59.301ms 12 MB, 10n 604.413ms 12 MB: time 10.2x, peak memory 1.0x, pass
