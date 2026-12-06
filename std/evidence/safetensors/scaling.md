kind: scaling
module: safetensors
result: pass
commit: cdc63fb69
source: 8b5542ab2be2a65a8772d3332f9359c2f7027e6c96c6df23d76154ba678d47cb
date: 2026-12-06
host: linux/arm64 host 4
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 4" safetensors
measure: 2 cases at n and 10n on arm64, best of 3, worst many_tensors; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 20s

Scaling evidence (decision 0769): the program std/evidence/safetensors/scaling, each case's work timed at n and 10n.

- many_tensors: n=100000 207.264ms 151 MB, 10n 2.090362s 1436 MB: time 10.1x, peak memory 9.5x, guard test, pass
- floats: n=4000000 103.908ms 48 MB, 10n 225.661ms 460 MB: time 2.2x, peak memory 9.4x, pass
