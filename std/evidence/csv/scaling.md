kind: scaling
module: csv
result: pass
commit: c6b7237ba
source: a310800b0a103f3af3b3eb16dd9402bc54a9e6c6afd7a6e2e6c059f7345db379
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" csv
measure: 4 cases at n and 10n on arm64, best of 3, worst quoted; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/csv/scaling, each case's work timed at n and 10n.

- plain: n=4000000 28.342ms 20 MB, 10n 212.786ms 179 MB: time 7.5x, peak memory 8.6x, guard test, pass
- quoted: n=4000000 25.17ms 24 MB, 10n 235.973ms 211 MB: time 9.4x, peak memory 8.6x, pass
- one_field: n=4000000 34.637ms 13 MB, 10n 312.578ms 73 MB: time 9.0x, peak memory 5.4x, pass
- format: n=2000000 25.615ms 14 MB, 10n 207.606ms 113 MB: time 8.1x, peak memory 7.9x, pass
