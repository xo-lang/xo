kind: scaling
module: path
result: pass
commit: 393e88930
source: ce2f3e38e58e62eddd6bc3738cf0504b8b3ac4361a0e251b4fc9a9e6c9f9716e
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" path
measure: 3 cases at n and 10n on arm64, best of 3, worst parts; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 6s

Scaling evidence (decision 0769): the program std/evidence/path/scaling, each case's work timed at n and 10n.

- clean: n=4000000 28.473ms 11 MB, 10n 271.591ms 86 MB: time 9.5x, peak memory 7.4x, guard test, pass
- joins: n=1000000 87.418ms 11 MB, 10n 885.871ms 11 MB: time 10.1x, peak memory 1.0x, pass
- parts: n=1000000 42.127ms 11 MB, 10n 429.92ms 11 MB: time 10.2x, peak memory 1.0x, pass
