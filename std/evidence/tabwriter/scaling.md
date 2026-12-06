kind: scaling
module: tabwriter
result: pass
commit: 662b55b4d
source: 3c8c7d20fed3259169c9750ba55aabe00a7dc7c4e8dd820355f9d4221827d6a0
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" tabwriter
measure: 3 cases at n and 10n on arm64, best of 3, worst rows; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 5s

Scaling evidence (decision 0769): the program std/evidence/tabwriter/scaling, each case's work timed at n and 10n.

- rows: n=400000 45.272ms 83 MB, 10n 488.403ms 815 MB: time 10.8x, peak memory 9.8x, guard test, pass
- one_line: n=400000 22.588ms 50 MB, 10n 217.395ms 474 MB: time 9.6x, peak memory 9.4x, pass
- byte_writes: n=200000 35.762ms 44 MB, 10n 346.407ms 408 MB: time 9.7x, peak memory 9.1x, pass
