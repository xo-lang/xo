kind: scaling
module: sqlite
result: pass
commit: 2365e0b9d
source: 24705366052d902599d5b05e6e32a6bcff52839e76d89050679a333325588786
date: 2026-11-24
host: linux/arm64
command: go run ./scripts/stdproven scaling -host "linux/arm64" sqlite
measure: 8 cases at n and 10n on arm64, best of 3, worst scan; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2m14s

Scaling evidence (decision 0769): the program std/evidence/sqlite/scaling, each case's work timed at n and 10n.

- insert: n=20000 54.969ms 46 MB, 10n 544.918ms 46 MB: time 9.9x, peak memory 1.0x, pass
- scan: n=200000 140.059ms 60 MB, 10n 1.983739s 556 MB: time 14.2x, peak memory 9.2x, pass
- query: n=100000 123.611ms 46 MB, 10n 1.455083s 307 MB: time 11.8x, peak memory 6.7x, pass
- lookup: n=30000 117.421ms 46 MB, 10n 1.343017s 46 MB: time 11.4x, peak memory 1.0x, pass
- wide_blob: n=20000000 146.14ms 81 MB, 10n 1.558311s 778 MB: time 10.7x, peak memory 9.5x, pass
- wide_text: n=20000000 275.251ms 81 MB, 10n 3.137118s 778 MB: time 11.4x, peak memory 9.5x, pass
- many_params: n=3000 26.734ms 46 MB, 10n 365.504ms 46 MB: time 13.7x, peak memory 1.0x, pass
- config: n=100000 42.253ms 46 MB, 10n 377.303ms 87 MB: time 8.9x, peak memory 1.9x, guard test, pass
