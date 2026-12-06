kind: scaling
module: publicsuffix
result: pass
commit: a4703b7de
source: 3a4e2637f0372ca0dd50cc81405643905ee7e911f9c33270153c037ba4d81fa2
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" publicsuffix
measure: 2 cases at n and 10n on arm64, best of 3, worst suffix; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/publicsuffix/scaling, each case's work timed at n and 10n.

- etld1: n=400000 42.881ms 13 MB, 10n 424.724ms 13 MB: time 9.9x, peak memory 1.0x, guard test, pass
- suffix: n=400000 32.174ms 13 MB, 10n 326.831ms 13 MB: time 10.2x, peak memory 1.0x, pass
