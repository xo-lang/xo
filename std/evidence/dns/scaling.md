kind: scaling
module: dns
result: pass
commit: 966fb0507
source: 0dc0459db36dfb0f1ace5c51035c1d9a0f91e85ecb12faf90b4a4b1bce963e7f
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" dns
measure: 2 cases at n and 10n on arm64, best of 3, worst mx_answer; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/dns/scaling, each case's work timed at n and 10n.

- txt_answer: n=1500 12.509ms 13 MB, 10n 122.063ms 13 MB: time 9.8x, peak memory 1.0x, guard test, pass
- mx_answer: n=1200 22.591ms 13 MB, 10n 220.656ms 13 MB: time 9.8x, peak memory 1.0x, pass
