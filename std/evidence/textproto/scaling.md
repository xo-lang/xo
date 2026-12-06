kind: scaling
module: textproto
result: pass
commit: 2b21c7699
source: 3ee6c206038dafad864801f91bf39b968b19e5e2a161726cd9d33bc0552b0da8
date: 2026-12-06
host: linux/arm64
command: go run ./scripts/stdproven scaling -host "linux/arm64" textproto
measure: 4 cases at n and 10n on arm64, best of 3, worst dot_body; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 5s

Scaling evidence (decision 0769): the program std/evidence/textproto/scaling, each case's work timed at n and 10n.

- many_keys: n=200000 32.827ms 55 MB, 10n 355.125ms 437 MB: time 10.8x, peak memory 7.9x, pass
- one_key: n=200000 13.601ms 19 MB, 10n 107.957ms 168 MB: time 7.9x, peak memory 8.5x, guard test, pass
- continued: n=800000 10.416ms 23 MB, 10n 98.862ms 215 MB: time 9.5x, peak memory 9.1x, pass
- dot_body: n=800000 16.165ms 29 MB, 10n 178.463ms 273 MB: time 11.0x, peak memory 9.2x, pass
