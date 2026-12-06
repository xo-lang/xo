kind: scaling
module: compress
result: pass
commit: 662b55b4d
source: 1344062f50b32b2eee230c356bcee0b7c9494c0ea3fe4b89f58bd691f63d89ba
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" compress
measure: 4 cases at n and 10n on arm64, best of 3, worst small_writes; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 8s

Scaling evidence (decision 0769): the program std/evidence/compress/scaling, each case's work timed at n and 10n.

- gzip: n=4000000 27.338ms 11 MB, 10n 261.301ms 79 MB: time 9.6x, peak memory 6.7x, pass
- gunzip: n=8000000 19.35ms 20 MB, 10n 115.007ms 155 MB: time 5.9x, peak memory 7.5x, guard test, pass
- zeros_inflate: n=40000000 25.137ms 98 MB, 10n 226.682ms 858 MB: time 9.0x, peak memory 8.7x, pass
- small_writes: n=200000 13.118ms 11 MB, 10n 126.479ms 11 MB: time 9.6x, peak memory 1.0x, pass
