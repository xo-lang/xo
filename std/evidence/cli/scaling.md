kind: scaling
module: cli
result: pass
commit: dfaceb496
source: 4ba751e4a9898878f24bae34f1b1780bcaf3300f77cc8ad8eab6e3e3cef4112c
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" cli
measure: 3 cases at n and 10n on arm64, best of 3, worst repeated_flag; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/cli/scaling, each case's work timed at n and 10n.

- positionals: n=400000 11.951ms 41 MB, 10n 104.099ms 341 MB: time 8.7x, peak memory 8.3x, guard test, pass
- repeated_flag: n=600000 27.411ms 45 MB, 10n 244.628ms 417 MB: time 8.9x, peak memory 9.3x, pass
- many_flags: n=50000 13.476ms 28 MB, 10n 116.283ms 217 MB: time 8.6x, peak memory 7.7x, pass
