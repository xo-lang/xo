kind: scaling
module: migrate
result: pass
commit: deb8d5032
source: ff27d02ce06b847f0cd2c59b1e41a953c4f5a21b8b71e6211f4ecc0398a849b5
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" migrate
measure: 3 cases at n and 10n on arm64, best of 3, worst dollar; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/migrate/scaling, each case's work timed at n and 10n.

- statements: n=4000000 14.959ms 16 MB, 10n 135.208ms 132 MB: time 9.0x, peak memory 8.0x, pass
- block: n=8000000 10.699ms 21 MB, 10n 90.671ms 190 MB: time 8.5x, peak memory 9.0x, guard test, pass
- dollar: n=4000000 12.141ms 13 MB, 10n 110.823ms 109 MB: time 9.1x, peak memory 8.2x, pass
