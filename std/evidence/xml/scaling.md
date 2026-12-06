kind: scaling
module: xml
result: pass
commit: a977dbc47
source: e404476cdb756a00dd40e32c95466e8da699229273fb0b42ff23a03022a015ba
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" xml
measure: 3 cases at n and 10n on arm64, best of 3, worst entities; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/xml/scaling, each case's work timed at n and 10n.

- elements: n=2000000 21.515ms 28 MB, 10n 206.914ms 243 MB: time 9.6x, peak memory 8.7x, guard test, pass
- entities: n=4000000 58.372ms 49 MB, 10n 570.282ms 427 MB: time 9.8x, peak memory 8.6x, pass
- many_attrs: n=2000000 34.378ms 20 MB, 10n 292.482ms 171 MB: time 8.5x, peak memory 8.6x, pass
