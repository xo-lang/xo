kind: scaling
module: archive
result: pass
commit: c6b7237ba
source: 2d1d60030f03f7ab08f7fb732939ab70eeab4000f342206d974878de7a7f8b8b
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" archive
measure: 3 cases at n and 10n on arm64, best of 3, worst untar; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 8s

Scaling evidence (decision 0769): the program std/evidence/archive/scaling, each case's work timed at n and 10n.

- untar: n=16000000 27.794ms 28 MB, 10n 316.441ms 276 MB: time 11.4x, peak memory 9.7x, guard test, pass
- unzip: n=16000000 29.018ms 32 MB, 10n 287.203ms 264 MB: time 9.9x, peak memory 8.2x, pass
- gunzip: n=16000000 19.308ms 36 MB, 10n 158.13ms 308 MB: time 8.2x, peak memory 8.5x, pass
