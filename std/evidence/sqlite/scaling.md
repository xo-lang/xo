kind: scaling
module: sqlite
result: pass
commit: 82e686afb
source: 5b03c37c37e268b8d49f5d24f8e713ded7e36cde5b76d6877c4673d13d2edfd2
date: 2026-12-06
host: linux/arm64
command: go run ./scripts/stdproven scaling -host "linux/arm64" sqlite
measure: 8 cases at n and 10n on arm64, best of 3, worst insert; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 38s

Scaling evidence (decision 0769): the program std/evidence/sqlite/scaling, each case's work timed at n and 10n.

- insert: n=20000 20.559ms 13 MB, 10n 221.624ms 13 MB: time 10.8x, peak memory 1.0x, pass
- scan: n=200000 49.613ms 60 MB, 10n 494.011ms 551 MB: time 10.0x, peak memory 9.1x, pass
- query: n=100000 15.057ms 37 MB, 10n 146.682ms 300 MB: time 9.7x, peak memory 8.0x, pass
- lookup: n=30000 57.313ms 13 MB, 10n 599.625ms 16 MB: time 10.5x, peak memory 1.2x, pass
- wide_blob: n=20000000 63.119ms 82 MB, 10n 475.189ms 779 MB: time 7.5x, peak memory 9.5x, pass
- wide_text: n=20000000 71.84ms 82 MB, 10n 535.768ms 779 MB: time 7.5x, peak memory 9.5x, pass
- many_params: n=3000 20.067ms 13 MB, 10n 204.035ms 18 MB: time 10.2x, peak memory 1.3x, pass
- config: n=900 85.931ms 13 MB, 10n 869.923ms 13 MB: time 10.1x, peak memory 1.0x, guard test, pass
