kind: scaling
module: url
result: pass
commit: fce3884ec
source: 1a74f54a4f1d37df5cdbadda32892d03093566f4c452f9c8cdac9324d7e20650
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" url
measure: 3 cases at n and 10n on arm64, best of 3, worst escape; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/url/scaling, each case's work timed at n and 10n.

- parse_query: n=8000000 18.074ms 17 MB, 10n 171.407ms 143 MB: time 9.5x, peak memory 8.1x, guard test, pass
- escape: n=8000000 17.379ms 22 MB, 10n 168.561ms 206 MB: time 9.7x, peak memory 9.2x, pass
- long_path: n=8000000 20.603ms 23 MB, 10n 197.517ms 220 MB: time 9.6x, peak memory 9.3x, pass
