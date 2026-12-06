kind: scaling
module: cookiejar
result: pass
commit: deb8d5032
source: d2f0e16e842c947d6b4269bc216385d9494ed85858cc9d4be4c9f5b2eaa850da
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" cookiejar
measure: 3 cases at n and 10n on arm64, best of 3, worst one_host; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 10s

Scaling evidence (decision 0769): the program std/evidence/cookiejar/scaling, each case's work timed at n and 10n.

- hosts: n=200000 130.401ms 105 MB, 10n 1.334974s 1051 MB: time 10.2x, peak memory 9.9x, guard test, pass
- one_host: n=20000 53.702ms 14 MB, 10n 594.431ms 105 MB: time 11.1x, peak memory 7.3x, pass
- replace: n=400000 82.792ms 14 MB, 10n 826.413ms 14 MB: time 10.0x, peak memory 1.0x, pass
