kind: scaling
module: tls
result: pass
commit: 6a7111bde
source: fbb5fd4a399ddf38eaca1a10b36f7af200668d124650cebc0f001b6d956f2647
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" tls
measure: 3 cases at n and 10n on arm64, best of 3, worst bulk12; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/tls/scaling, each case's work timed at n and 10n.

- bulk13: n=40000000 21.419ms 13 MB, 10n 197.322ms 13 MB: time 9.2x, peak memory 1.0x, guard test, pass
- bulk12: n=40000000 27.887ms 13 MB, 10n 267.962ms 13 MB: time 9.6x, peak memory 1.0x, pass
- handshakes: n=8000000 12.095ms 13 MB, 10n 113.983ms 13 MB: time 9.4x, peak memory 1.0x, pass
