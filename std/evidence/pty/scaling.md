kind: scaling
module: pty
result: pass
commit: 6a7111bde
source: c5b35ced1a489c0b3bd23f0fd7313369e61aacf81879ceb8a2c331e522a941d5
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" pty
measure: 2 cases at n and 10n on arm64, best of 3, worst input; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/pty/scaling, each case's work timed at n and 10n.

- output: n=4000000 18.217ms 11 MB, 10n 170.196ms 11 MB: time 9.3x, peak memory 1.0x, guard test, pass
- input: n=4000000 21.951ms 11 MB, 10n 216.64ms 11 MB: time 9.9x, peak memory 1.0x, pass
