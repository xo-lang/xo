kind: scaling
module: protodesc
result: pass
commit: a977dbc47
source: 377682eeee5524d5331bb17885d50b6a874ba617b541224b6c61020bc8548d07
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" protodesc
measure: 2 cases at n and 10n on arm64, best of 3, worst decode; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/protodesc/scaling, each case's work timed at n and 10n.

- decode: n=4000000 32.995ms 107 MB, 10n 312.131ms 1020 MB: time 9.5x, peak memory 9.5x, guard test, pass
- encode: n=4000000 23.583ms 100 MB, 10n 203.361ms 967 MB: time 8.6x, peak memory 9.7x, pass
