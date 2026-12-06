kind: scaling
module: brotli
result: pass
commit: a977dbc47
source: 38ce777c1599e3d11f0e78f5f62bc6b920db7217f6f4f2d107e2dde2d60defaf
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" brotli
measure: 3 cases at n and 10n on arm64, best of 3, worst encode; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 10s

Scaling evidence (decision 0769): the program std/evidence/brotli/scaling, each case's work timed at n and 10n.

- encode: n=2000000 122.243ms 26 MB, 10n 1.398974s 96 MB: time 11.4x, peak memory 3.6x, pass
- decode: n=8000000 15.175ms 37 MB, 10n 105.417ms 106 MB: time 6.9x, peak memory 2.9x, guard test, pass
- zeros: n=40000000 18.504ms 68 MB, 10n 180.311ms 467 MB: time 9.7x, peak memory 6.8x, pass
