kind: scaling
module: base64
result: pass
commit: 662b55b4d
source: 9887319486586c871f5ac58de2e8ad4230279c8e16e7596469a2fe17c1ceca46
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" base64
measure: 5 cases at n and 10n on arm64, best of 3, worst encode; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 5s

Scaling evidence (decision 0769): the program std/evidence/base64/scaling, each case's work timed at n and 10n.

- encode: n=8000000 21.585ms 18 MB, 10n 209.733ms 179 MB: time 9.7x, peak memory 9.5x, pass
- decode: n=8000000 21.861ms 18 MB, 10n 190.872ms 179 MB: time 8.7x, peak memory 9.5x, pass
- one_letter: n=8000000 22.521ms 14 MB, 10n 194.336ms 134 MB: time 8.6x, peak memory 9.4x, guard test, pass
- wrapped: n=4000000 22.294ms 11 MB, 10n 188.916ms 103 MB: time 8.5x, peak memory 8.7x, pass
- raw_url: n=8000000 22.315ms 18 MB, 10n 207.902ms 179 MB: time 9.3x, peak memory 9.5x, pass
