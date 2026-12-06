kind: scaling
module: protoparse
result: pass
commit: fce3884ec
source: 11715f2e3d4d53aef70a22449ecf8a1a862fd1fce6bc758d2289bc185eead8ac
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" protoparse
measure: 2 cases at n and 10n on arm64, best of 3, worst tokens; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/protoparse/scaling, each case's work timed at n and 10n.

- parse: n=2000000 36.023ms 84 MB, 10n 332.676ms 788 MB: time 9.2x, peak memory 9.3x, guard test, pass
- tokens: n=4000000 23.149ms 91 MB, 10n 225.925ms 863 MB: time 9.8x, peak memory 9.5x, pass
