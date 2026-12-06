kind: scaling
module: yaml
result: pass
commit: a4703b7de
source: 410655bfc8a219a1c4f86f3eea02729bb9e9d80eaa01326611673c45c42b6c86
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" yaml
measure: 3 cases at n and 10n on arm64, best of 3, worst block; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 10s

Scaling evidence (decision 0769): the program std/evidence/yaml/scaling, each case's work timed at n and 10n.

- records: n=2000000 107.212ms 171 MB, 10n 1.000039s 1568 MB: time 9.3x, peak memory 9.1x, guard test, pass
- block: n=4000000 38.973ms 13 MB, 10n 371.354ms 76 MB: time 9.5x, peak memory 5.5x, pass
- flow: n=2000000 119.697ms 71 MB, 10n 1.108011s 666 MB: time 9.3x, peak memory 9.3x, pass
