kind: scaling
module: timego
result: pass
commit: a977dbc47
source: 2652b9b4187c094ee5a1913531ef19ee219ab74a92212a6b63ad9f044ae858d4
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" timego
measure: 3 cases at n and 10n on arm64, best of 3, worst all_fields; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 17s

Scaling evidence (decision 0769): the program std/evidence/timego/scaling, each case's work timed at n and 10n.

- format: n=400000 181.187ms 13 MB, 10n 1.819983s 13 MB: time 10.0x, peak memory 1.0x, guard test, pass
- parse: n=200000 175.299ms 13 MB, 10n 1.764413s 13 MB: time 10.1x, peak memory 1.0x, pass
- all_fields: n=200000 117.788ms 13 MB, 10n 1.19375s 13 MB: time 10.1x, peak memory 1.0x, pass
