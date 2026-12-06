kind: scaling
module: png
result: pass
commit: 259539298
source: db26b4c8189747be361a69405c610bf2e9bed1fc0f9f5a4e0091cbbda30c78ac
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" png
measure: 2 cases at n and 10n on arm64, best of 3, worst encode; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 32s

Scaling evidence (decision 0769): the program std/evidence/png/scaling, each case's work timed at n and 10n.

- decode: n=8000000 27.343ms 27 MB, 10n 265.617ms 310 MB: time 9.7x, peak memory 11.4x, guard test, pass
- encode: n=4000000 306.903ms 13 MB, 10n 3.007796s 102 MB: time 9.8x, peak memory 7.3x, pass
