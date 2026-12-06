kind: scaling
module: otlp
result: pass
commit: a977dbc47
source: 47be0aa6141c1ac7ab9f8f1dbf4b764d6ddb2f8afdb8ed71dc16b7737020f6c9
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" otlp
measure: 3 cases at n and 10n on arm64, best of 3, worst traces; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/otlp/scaling, each case's work timed at n and 10n.

- traces: n=4000000 18.925ms 52 MB, 10n 175.155ms 482 MB: time 9.3x, peak memory 9.1x, guard test, pass
- traces_json: n=2000000 19.296ms 39 MB, 10n 162.355ms 340 MB: time 8.4x, peak memory 8.7x, pass
- many_attrs: n=4000000 15.675ms 23 MB, 10n 133.792ms 229 MB: time 8.5x, peak memory 9.6x, pass
