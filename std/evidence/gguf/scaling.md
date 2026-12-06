kind: scaling
module: gguf
result: pass
commit: e31e44f5f
source: 770e3842f667d8162810dc8415e12e65c8f91fa30f50ffbbbb7d09cd414d0b85
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" gguf
measure: 2 cases at n and 10n on arm64, best of 3, worst many_kv; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/gguf/scaling, each case's work timed at n and 10n.

- many_kv: n=4000000 11.913ms 37 MB, 10n 113.973ms 324 MB: time 9.6x, peak memory 8.6x, guard test, pass
- many_tensors: n=4000000 10.873ms 46 MB, 10n 102.622ms 447 MB: time 9.4x, peak memory 9.7x, pass
