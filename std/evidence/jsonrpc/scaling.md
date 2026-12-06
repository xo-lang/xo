kind: scaling
module: jsonrpc
result: pass
commit: a977dbc47
source: fca2a9b944062cdbaa639afb283a4869a9eae2f8b44609f9530833ca72432cdd
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" jsonrpc
measure: 3 cases at n and 10n on arm64, best of 3, worst params; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/jsonrpc/scaling, each case's work timed at n and 10n.

- params: n=4000000 13.747ms 43 MB, 10n 134.862ms 396 MB: time 9.8x, peak memory 9.2x, guard test, pass
- long_string: n=8000000 26.246ms 18 MB, 10n 245.006ms 155 MB: time 9.3x, peak memory 8.5x, pass
- batch: n=2000000 25.94ms 24 MB, 10n 220.188ms 216 MB: time 8.5x, peak memory 8.7x, pass
