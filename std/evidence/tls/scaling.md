kind: scaling
module: tls
result: pass
commit: ef8880e80
source: 5cbc3c4ba33ce5e297e836a4703738a4ad1e315056ddc737562cbad0c89de758
date: 2026-12-06
host: linux/arm64
command: go run ./scripts/stdproven scaling -host "linux/arm64" tls
measure: 3 cases at n and 10n on arm64, best of 3, worst bulk12; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/tls/scaling, each case's work timed at n and 10n.

- bulk13: n=40000000 19.485ms 14 MB, 10n 179.456ms 14 MB: time 9.2x, peak memory 1.0x, guard test, pass
- bulk12: n=40000000 26.128ms 14 MB, 10n 250.212ms 14 MB: time 9.6x, peak memory 1.0x, pass
- handshakes: n=8000000 11.858ms 14 MB, 10n 107.588ms 14 MB: time 9.1x, peak memory 1.0x, pass
