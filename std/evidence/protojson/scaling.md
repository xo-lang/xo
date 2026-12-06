kind: scaling
module: protojson
result: pass
commit: a977dbc47
source: dd250393aeb94e3e7e496aa769d33f65664791143449959190161cbb3d844569
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" protojson
measure: 3 cases at n and 10n on arm64, best of 3, worst one_string; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/protojson/scaling, each case's work timed at n and 10n.

- unmarshal: n=2000000 17.136ms 16 MB, 10n 155.009ms 119 MB: time 9.0x, peak memory 7.2x, guard test, pass
- marshal: n=2000000 16.615ms 18 MB, 10n 138.53ms 131 MB: time 8.3x, peak memory 7.1x, pass
- one_string: n=8000000 19.538ms 32 MB, 10n 181.669ms 339 MB: time 9.3x, peak memory 10.3x, pass
