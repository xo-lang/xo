kind: scaling
module: bufio
result: pass
commit: c6b7237ba
source: 8d4ec22c76fb8cbf69b8d296f657a191a81ce0b47de8d4ef0a0cc5c70f39725b
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" bufio
measure: 4 cases at n and 10n on arm64, best of 3, worst lines; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 5s

Scaling evidence (decision 0769): the program std/evidence/bufio/scaling, each case's work timed at n and 10n.

- lines: n=8000000 42.365ms 12 MB, 10n 422.792ms 77 MB: time 10.0x, peak memory 6.4x, guard test, pass
- until: n=8000000 28.1ms 12 MB, 10n 279.617ms 77 MB: time 10.0x, peak memory 6.4x, pass
- long_line: n=4000000 25.16ms 12 MB, 10n 113.223ms 79 MB: time 4.5x, peak memory 6.6x, pass
- exact: n=8000000 18.06ms 16 MB, 10n 66.67ms 153 MB: time 3.7x, peak memory 9.4x, pass
