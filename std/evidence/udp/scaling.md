kind: scaling
module: udp
result: pass
commit: fce3884ec
source: ccdb9182240f934cc7265f3c23e80764a0ec80c12ecd1dfd062d7082bea67203
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" udp
measure: 2 cases at n and 10n on arm64, best of 3, worst self_1k; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/udp/scaling, each case's work timed at n and 10n.

- self_1k: n=40000000 45.778ms 13 MB, 10n 459.667ms 13 MB: time 10.0x, peak memory 1.0x, guard test, pass
- pair_16: n=400000 50.303ms 13 MB, 10n 499.135ms 13 MB: time 9.9x, peak memory 1.0x, pass
