kind: scaling
module: toml
result: pass
commit: a4703b7de
source: 55aeeda4d64c4f9468662225f41d2f8772bfb1cd4e83f2ec2f4fcc69e25179fe
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" toml
measure: 3 cases at n and 10n on arm64, best of 3, worst long_string; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/toml/scaling, each case's work timed at n and 10n.

- keys: n=2000000 38.792ms 22 MB, 10n 325.057ms 167 MB: time 8.4x, peak memory 7.4x, guard test, pass
- array_tables: n=2000000 40.975ms 29 MB, 10n 373.773ms 262 MB: time 9.1x, peak memory 9.0x, pass
- long_string: n=4000000 34.263ms 14 MB, 10n 316.903ms 101 MB: time 9.2x, peak memory 7.2x, pass
